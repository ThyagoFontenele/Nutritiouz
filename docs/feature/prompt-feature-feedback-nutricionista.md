# Feature: Feedback do nutricionista sobre as interações com a IA

> **Nota de evolução.** Esta é a especificação original, mantida como registro. A tela do
> paciente descrita aqui (`/feedback-nutricionista`, somente leitura) **evoluiu para um chat**
> entre nutricionista e paciente (`/chat-nutricionista` e `/nutritionist/patients/:id/chat`), em
> que o feedback continua sendo dado na aba Histórico de IA e aparece como item da conversa, e o
> paciente pode responder. As rotas `/user/ai-feedback*` foram substituídas por `/user/chat*`.
> Comportamento atual: [`especificacao-requisitos.md`](../especificacao-requisitos.md) §3.8 e
> §3.10, [`casos-de-uso.md`](../casos-de-uso.md) CDU-23 e CDU-34,
> [`backend-architecture.md`](../backend-architecture.md) ("Chat entre nutricionista e paciente"
> e "Tempo real (SSE)") e [`guidelines-database.md`](../guidelines-database.md) §3.17.

> **Como usar este documento**
> Você vai implementar esta feature no app Nutritiouz.
> 1. Leia o documento inteiro antes de escrever qualquer código.
> 2. A **Seção 8 (Perguntas abertas)** contém decisões que ainda não foram tomadas. **Não decida por conta própria e não implemente nada que dependa delas** — responda/pergunte primeiro.
> 3. Escopo é fechado: o que não está aqui, não faça. Se algo parecer necessário e não estiver descrito, pare e pergunte.
> 4. Antes de propor código, explique em poucas linhas onde vai mexer e por quê.

---

## 1. Contexto

O app tem dois perfis: **paciente** e **nutricionista**. O paciente interage com uma IA (pergunta → resposta) e essas interações ficam registradas.

O nutricionista já tem uma tela de **Histórico de uso da IA**, onde vê as interações do paciente. Hoje essa tela é **somente leitura**.

## 2. Objetivo

Transformar o histórico em um canal de feedback: o nutricionista avalia e/ou comenta cada interação da IA, o paciente é avisado e lê esse feedback numa tela de conversa dedicada.

**Teste de sucesso, em uma frase:** o paciente consegue ver, em um só lugar, o que o nutricionista achou de cada resposta que a IA deu a ele.

## 3. Fora de escopo

Não implemente, mesmo que pareça natural:

- Paciente responder ao nutricionista — a tela de conversa é **somente leitura** para o paciente.
- Feedback sobre qualquer coisa que não seja uma interação com a IA.
- Feedback do próprio paciente sobre a IA (like/dislike do paciente).
- Relatórios, métricas ou agregações de feedback.
- Edição/moderação do conteúdo gerado pela IA.
- Notificação push fora do app (ver 8.1).

---

## 4. Escopo funcional

### 4.1 Nutricionista — dar feedback (tela de histórico existente)

**Comportamento**

- Cada item do histórico ganha três affordances: **like**, **dislike** e **comentário**.
- Like e dislike são mutuamente exclusivos. Trocar de um para o outro acontece em uma única ação — não exige desmarcar antes.
- Tocar na avaliação já ativa a remove (toggle), voltando o item ao estado "sem avaliação".
- Combinações válidas de feedback: **só avaliação**, **só comentário**, ou **os dois**.
- Uma interação da IA tem **no máximo um feedback por nutricionista**. Enviar de novo atualiza o que existe; nunca cria um segundo.
- O comentário é salvo apenas em confirmação explícita — não a cada tecla digitada. Espaços nas pontas são ignorados; comentário só com espaços equivale a comentário vazio.
- O nutricionista pode **editar** e **remover** o próprio feedback a qualquer momento.
- Ao recarregar ou reabrir a tela, o estado salvo aparece refletido na UI: avaliação marcada, comentário preenchido.
- Não pode haver estado ambíguo: "ainda não avaliei" e "avaliei e depois removi" devem ser visualmente o mesmo estado limpo, e ambos diferentes de "tenho feedback salvo".

**Estados que a tela precisa cobrir**

- Salvando, salvo, e **falha** — com caminho para tentar de novo.
- Em caso de falha, a UI **não** pode continuar mostrando como salvo um feedback que não chegou ao servidor.

### 4.2 Paciente — sinal de feedback novo na toolbar

- Indicador visual (badge vermelho) associado ao ícone do nutricionista na toolbar, posicionado **abaixo do ícone**.
- Visível enquanto existir ao menos **um feedback não lido** pelo paciente.
- Tocar no ícone leva à tela de conversa com o nutricionista (4.3).
- Abrir essa tela marca os feedbacks pendentes como lidos **em lote** — o paciente não precisa rolar até o fim nem abrir item por item — e o indicador some.
- O estado de leitura é **por paciente** e sobrevive a fechar e reabrir o app.

### 4.3 Paciente — tela de conversa com o nutricionista

- Lista em layout de chat simples, ordenada cronologicamente.
- Cada item exibe, nesta ordem: **o bloco da interação com a IA** (pergunta do paciente + resposta da IA) e, logo abaixo, **o feedback do nutricionista** (avaliação, comentário quando houver, e data).
- A lista traz **apenas interações que receberam feedback**. Interação sem feedback não aparece.
- Item não lido é visualmente distinguível de item já lido, ao menos na primeira abertura.
- Estado vazio explícito quando não existe nenhum feedback — nunca uma tela em branco ou um loading que não termina.
- Somente leitura.

---

## 5. Restrições de implementação

1. **Reuso obrigatório do bloco de interação com a IA.** A tela do paciente e o histórico do nutricionista renderizam esse bloco a partir do **mesmo componente**. Se hoje ele estiver acoplado à tela de histórico, **extraia para um componente compartilhado** e faça as duas telas consumirem essa extração. Não duplique markup nem lógica de formatação. Se ao final existir markup duplicado, a implementação está errada — refatore.
2. **Siga o que o repositório já faz.** Consulte `docs/guidelines-frontend.md`, `docs/backend-architecture.md` e `docs/guidelines-database.md` e mantenha os padrões existentes de estado, navegação, camadas e nomenclatura. Não introduza biblioteca, padrão de estado ou estilo de rota novos — se achar que é indispensável, pare e pergunte.
3. **Autorização é no servidor.** Esconder um botão na UI não é controle de acesso: toda escrita e leitura de feedback é verificada no backend.
4. Textos de interface em **pt-BR**, no tom das telas existentes.
5. Datas exibidas no fuso do usuário e no mesmo formato já usado no app.
6. Like e dislike precisam de rótulo acessível — não depender apenas do ícone.
7. Nenhuma mudança de comportamento nas partes do histórico que não são feedback.

---

## 6. Critérios de aceite

Cada critério deve ser verificável rodando o app.

**Nutricionista**

- **CA-01** Dado um item sem avaliação, quando o nutricionista toca em like, então like fica marcado, dislike não, e o estado persiste após recarregar a tela.
- **CA-02** Dado um item com like marcado, quando toca em dislike, então dislike fica marcado e like desmarcado — em uma única ação.
- **CA-03** Dado um item com like marcado, quando toca em like de novo, então o item volta a "sem avaliação" e assim permanece após recarregar.
- **CA-04** Dado um item sem avaliação, quando o nutricionista escreve e confirma um comentário, então o comentário aparece salvo e persiste após recarregar, sem nenhuma avaliação marcada.
- **CA-05** Avaliação e comentário salvos no mesmo item persistem juntos após recarregar.
- **CA-06** Editar um comentário já salvo substitui o anterior — após recarregar aparece somente o texto novo.
- **CA-07** Remover o feedback devolve o item ao estado inicial (sem avaliação, sem comentário) na tela do nutricionista.
- **CA-08** Dado que o nutricionista já deu feedback numa interação, nenhuma sequência de ações (toques repetidos, dois dispositivos, reenvio) produz dois feedbacks dele para a mesma interação.
- **CA-09** Dado que o salvamento falha, então a UI informa o erro, oferece tentar de novo e não exibe o feedback como salvo.

**Paciente — notificação**

- **CA-10** Dado ao menos um feedback não lido, quando o paciente abre o app, então o badge aparece abaixo do ícone do nutricionista na toolbar.
- **CA-11** Dado nenhum feedback não lido, então nenhum badge é exibido.
- **CA-12** Tocar no ícone do nutricionista abre a tela de conversa.
- **CA-13** Dados 3 feedbacks não lidos, quando o paciente abre a tela e volta, então o badge some — e continua ausente depois de fechar e reabrir o app.

**Paciente — tela de conversa**

- **CA-14** Cada item mostra pergunta do paciente, resposta da IA, avaliação, comentário (quando houver) e data.
- **CA-15** Interações sem feedback não aparecem na lista.
- **CA-16** A lista está ordenada cronologicamente e mantém a mesma ordem após recarregar.
- **CA-17** Paciente sem nenhum feedback vê um estado vazio explicativo.

**Transversais**

- **CA-18** O bloco pergunta + resposta é renderizado pelo mesmo componente nas duas telas: uma alteração nele reflete em ambas. Não existe markup duplicado equivalente no projeto.
- **CA-19** A tela de histórico do nutricionista mantém todo o comportamento anterior para quem não interage com o feedback.

---

## 7. Definição de pronto

- Todos os critérios da Seção 6 verificados no app rodando.
- Testes automatizados no padrão que o repositório já usa, cobrindo no mínimo: exclusividade like/dislike, toggle, unicidade de feedback por nutricionista + interação, e marcação de lido em lote.
- No resumo da entrega, apontar explicitamente: o arquivo do componente compartilhado e as duas telas que o consomem (evidência do CA-18).
- Sem regressão na tela de histórico existente.
- Se a feature entrar na documentação do TCC, registrar os novos RF/RN/CDU em `docs/` seguindo o padrão de IDs já usado.

---

## 8. Perguntas abertas — responder antes de implementar

Nada aqui está decidido. Não escolha sozinho.

### 8.1 Bloqueiam a implementação

1. **Quem pode dar feedback?** Apenas o nutricionista vinculado ao paciente, ou qualquer nutricionista com acesso ao histórico dele?
2. **Se mais de um nutricionista pode avaliar a mesma interação**, a tela do paciente identifica o autor de cada feedback? E como ficam dois feedbacks para a mesma interação na lista — item repetido, ou um item com dois feedbacks?
3. **Feedback editado depois de lido volta a contar como não lido** (badge reaparece), ou uma edição é silenciosa?
4. **Feedback removido pelo nutricionista some da tela do paciente**, inclusive se já tiver sido lido? Se era o único não lido, o badge some sozinho?
5. **Remover a avaliação quando o comentário está vazio**: o feedback deixa de existir por completo (e some para o paciente), ou fica um registro vazio?
6. **Like sem comentário gera notificação** para o paciente, ou só comentário notifica?
7. **Interação da IA que falhou ou está sem resposta pode receber feedback?**
8. **Se a interação da IA for apagada**, o que acontece com o feedback associado?
9. **Ordem da conversa:** crescente (mais antigo no topo, como chat) ou decrescente? E a ordenação usa a data da **interação** ou a data do **feedback**?

### 8.2 Podem ser decididas durante, mas precisam de confirmação

10. **O badge mostra número** (quantidade de não lidos) ou apenas um ponto? Se número, tem teto ("9+")?
11. **O nutricionista vê se o paciente leu** o feedback?
12. **Volume e paginação:** as duas telas carregam tudo, ou precisam de paginação / scroll infinito?
13. **Atualização do badge:** precisa aparecer sem o paciente reabrir o app (tempo real / polling), ou basta recalcular quando a tela carrega?
14. **Push notification fora do app** entra agora ou fica para depois?
15. **Comentário:** tem limite de tamanho? Aceita quebra de linha? Precisa de algum tratamento do conteúdo?
16. **Entradas para a tela de conversa** além do ícone da toolbar (menu, deep link)?
17. **Paciente sem nutricionista vinculado:** o ícone da toolbar existe nesse caso? O que a tela mostra?
