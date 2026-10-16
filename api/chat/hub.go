// Package chat guarda quem está com o chat aberto e avisa essas conexões quando
// a conversa muda. Não conhece HTTP nem banco: os handlers publicam depois de
// gravar, e o stream SSE de cada tela aberta assina.
package chat

import "sync"

// PairKey identifica uma conversa. Um paciente tem no máximo um nutricionista,
// então o par é a unidade natural de assinatura.
type PairKey struct {
	NutritionistID uint
	PatientID      uint
}

// InboxKey é o canal de um nutricionista com todos os pacientes: a listagem de
// pacientes e o detalhe de um paciente assinam para atualizar os badges quando
// um paciente usa a IA ou escreve no chat. PatientID 0 nunca colide com uma
// conversa, porque ids de usuário começam em 1.
func InboxKey(nutritionistID uint) PairKey {
	return PairKey{NutritionistID: nutritionistID}
}

// Hub é um pub/sub em memória, por par. Basta para um processo só; com mais de
// uma instância da API ele vira Redis pub/sub sem mudar quem publica ou assina.
type Hub struct {
	mu   sync.Mutex
	subs map[PairKey]map[chan struct{}]struct{}
}

func NewHub() *Hub {
	return &Hub{subs: make(map[PairKey]map[chan struct{}]struct{})}
}

// Subscribe registra uma conexão no par. O canal tem capacidade 1 e o evento não
// carrega dados: quem assina só precisa saber que algo mudou para recarregar a
// timeline, então vários avisos seguidos se fundem num só e Publish nunca espera.
//
// unsubscribe precisa ser chamado quando a conexão termina; ele é idempotente.
func (h *Hub) Subscribe(key PairKey) (events <-chan struct{}, unsubscribe func()) {
	ch := make(chan struct{}, 1)

	h.mu.Lock()
	set, ok := h.subs[key]
	if !ok {
		set = make(map[chan struct{}]struct{})
		h.subs[key] = set
	}
	set[ch] = struct{}{}
	h.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			// O canal não é fechado: quem lê é o dono do ciclo de vida, e fechar
			// aqui só abriria espaço para um send em canal fechado.
			delete(set, ch)
			if len(set) == 0 && len(h.subs[key]) == 0 {
				delete(h.subs, key)
			}
		})
	}
}

// Publish avisa todas as conexões abertas do par. Nunca bloqueia quem publica:
// se o aviso anterior ainda não foi lido, o novo é redundante e é descartado.
func (h *Hub) Publish(key PairKey) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for ch := range h.subs[key] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Count diz quantas conexões o par tem abertas. Existe para os testes provarem
// que uma conexão encerrada sai do hub.
func (h *Hub) Count(key PairKey) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.subs[key])
}
