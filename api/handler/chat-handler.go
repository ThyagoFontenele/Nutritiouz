package handler

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/chat"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Chat entre nutricionista e paciente.
//
// A timeline junta duas fontes: as mensagens livres (ChatMessage) e o feedback
// que o nutricionista dá na aba Histórico de IA (AiHistoryFeedback), que aparece
// como item da conversa. Só os dois do vínculo ativo leem ou escrevem: toda
// consulta filtra pelo par (nutritionist_id, patient_id), e o par sai da sessão
// e do vínculo, nunca do corpo ou da query string.
//
// O tempo real é SSE: cada tela de chat aberta assina o par no chatHub, e toda
// mutação publica um aviso sem dados. A tela recarrega a timeline inteira, o
// que cobre criação, edição, exclusão e feedback com um protocolo só.

var chatHub = chat.NewHub()

const (
	// chatMessageListLimit é quantas mensagens recentes a timeline carrega. Não
	// há paginação: é uma conversa entre duas pessoas sobre um tratamento.
	chatMessageListLimit = 500
	// chatHeartbeat mantém a conexão SSE viva em proxies que derrubam conexões
	// ociosas e faz o servidor notar cedo um cliente que sumiu sem avisar.
	chatHeartbeat = 25 * time.Second
)

var (
	errChatTextEmpty   = errors.New("message is empty")
	errChatTextTooLong = errors.New("message is too long")
)

// ChatItem é um item da timeline, igual para os dois lados.
//
// ID só é único dentro de Kind: é o id da mensagem ou o da interação com a IA
// que recebeu o feedback. CreatedAt do feedback é a data da última edição, então
// um feedback editado volta para o fim da conversa, onde o paciente vê o "Novo".
//
// Unread é relativo a quem está vendo: mensagem do outro lado ainda não lida, ou
// feedback não lido (só para o paciente). Nunca diz a quem enviou se o outro leu.
type ChatItem struct {
	Kind      string             `json:"kind"`
	ID        uint               `json:"id"`
	CreatedAt time.Time          `json:"createdAt"`
	Sender    schemas.ChatSender `json:"sender"`
	Text      string             `json:"text,omitempty"`
	Edited    bool               `json:"edited,omitempty"`
	Entry     *AiHistoryEntry    `json:"entry,omitempty"`
	Unread    bool               `json:"unread,omitempty"`
}

const (
	chatKindMessage  = "message"
	chatKindFeedback = "feedback"
)

// normalizeChatText aplica as regras do texto: espaços nas pontas não contam, e
// o limite é em runas para um emoji valer um caractere, como no contador da tela.
func normalizeChatText(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", errChatTextEmpty
	}
	if len([]rune(text)) > schemas.ChatMessageMaxLength {
		return "", errChatTextTooLong
	}

	return text, nil
}

func chatItemFromMessage(message schemas.ChatMessage, viewer schemas.ChatSender) ChatItem {
	return ChatItem{
		Kind:      chatKindMessage,
		ID:        message.ID,
		CreatedAt: message.CreatedAt,
		Sender:    message.Sender,
		Text:      message.Body,
		Edited:    message.UpdatedAt.After(message.CreatedAt),
		Unread:    message.Sender != viewer && message.ReadAt == nil,
	}
}

// pairScope limita ChatMessage à conversa de um par.
func pairScope(conn *gorm.DB, key chat.PairKey) *gorm.DB {
	return conn.Table(tables.ChatMessage).
		Where("nutritionist_id = ? AND patient_id = ?", key.NutritionistID, key.PatientID)
}

// listChatTimeline monta a conversa do par em ordem cronológica, do ponto de
// vista de viewer. O vínculo já precisa ter sido checado por quem chama.
func listChatTimeline(key chat.PairKey, viewer schemas.ChatSender) ([]ChatItem, error) {
	entries, err := listFeedbackEntries(key.NutritionistID, key.PatientID)
	if err != nil {
		return nil, err
	}

	// As mais recentes: a busca é decrescente e a ordem cronológica vem do sort.
	messages := make([]schemas.ChatMessage, 0)
	err = pairScope(db, key).
		Order("created_at DESC, id DESC").
		Limit(chatMessageListLimit).
		Find(&messages).Error
	if err != nil {
		return nil, err
	}

	items := make([]ChatItem, 0, len(entries)+len(messages))
	for i := range entries {
		entry := entries[i]
		if entry.Feedback == nil {
			continue
		}

		unread := viewer == schemas.ChatSenderPatient && entry.Unread
		// O não lido vai no item, relativo a quem vê; dentro da entrada ele
		// chegaria ao nutricionista, que não deve saber se o paciente leu.
		entry.Unread = false

		items = append(items, ChatItem{
			Kind:      chatKindFeedback,
			ID:        entry.ID,
			CreatedAt: entry.Feedback.UpdatedAt,
			Sender:    schemas.ChatSenderNutritionist,
			Entry:     &entry,
			Unread:    unread,
		})
	}
	for _, message := range messages {
		items = append(items, chatItemFromMessage(message, viewer))
	}

	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		if items[i].Kind != items[j].Kind {
			return items[i].Kind == chatKindFeedback
		}
		return items[i].ID < items[j].ID
	})

	return items, nil
}

// countChatUnread soma o que viewer ainda não leu: mensagens do outro lado e,
// para o paciente, o feedback sobre a IA.
func countChatUnread(key chat.PairKey, viewer schemas.ChatSender) (int, error) {
	var unread int64
	err := pairScope(db, key).
		Where("sender <> ? AND read_at IS NULL", viewer).
		Count(&unread).Error
	if err != nil {
		return 0, err
	}

	if viewer != schemas.ChatSenderPatient {
		return int(unread), nil
	}

	feedback, err := countPatientUnreadFeedback(key.PatientID)
	if err != nil {
		return 0, err
	}

	return int(unread) + feedback, nil
}

// markChatRead marca como lido tudo o que viewer recebeu no par. Abrir a tela
// basta, como no feedback.
func markChatRead(key chat.PairKey, viewer schemas.ChatSender, at time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		err := pairScope(tx, key).
			Where("sender <> ? AND read_at IS NULL", viewer).
			Update("read_at", at).Error
		if err != nil {
			return err
		}

		if viewer != schemas.ChatSenderPatient {
			return nil
		}

		return markPatientFeedbackReadOn(tx, key.PatientID, at)
	})
}

func createChatMessage(key chat.PairKey, sender schemas.ChatSender, text string, now time.Time) (schemas.ChatMessage, error) {
	message := schemas.ChatMessage{
		NutritionistID: key.NutritionistID,
		PatientID:      key.PatientID,
		Sender:         sender,
		Body:           text,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err := db.Table(tables.ChatMessage).Create(&message).Error
	return message, err
}

// ownMessageScope é a única porta para editar ou excluir: a mensagem precisa ser
// do par e de quem está pedindo. Qualquer outra combinação vira "não encontrada",
// sem revelar se o id existe.
func ownMessageScope(conn *gorm.DB, key chat.PairKey, sender schemas.ChatSender, messageID uint) *gorm.DB {
	return pairScope(conn, key).Where("id = ? AND sender = ?", messageID, sender)
}

// updateChatMessage troca o texto de uma mensagem própria. A leitura não é
// zerada: editar corrige a mensagem, não gera uma nova notificação.
func updateChatMessage(key chat.PairKey, sender schemas.ChatSender, messageID uint, text string, now time.Time) (schemas.ChatMessage, error) {
	var message schemas.ChatMessage

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := ownMessageScope(tx, key, sender, messageID).First(&message).Error; err != nil {
			return err
		}

		message.Body = text
		message.UpdatedAt = now
		return tx.Table(tables.ChatMessage).
			Where("id = ?", message.ID).
			Updates(map[string]any{"body": text, "updated_at": now}).Error
	})

	return message, err
}

func deleteChatMessage(key chat.PairKey, sender schemas.ChatSender, messageID uint) error {
	result := ownMessageScope(db, key, sender, messageID).Delete(&schemas.ChatMessage{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// ---------------------------------------------------------------------------
// HTTP: autorização
// ---------------------------------------------------------------------------

// patientChatPair resolve a conversa do paciente logado. linked=false quando ele
// não tem nutricionista; a resposta de erro já foi escrita quando ok=false.
func patientChatPair(ctx *gin.Context) (key chat.PairKey, linked bool, ok bool) {
	user := GetAuthedUser(ctx)
	if user.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return chat.PairKey{}, false, false
	}

	link, linked, err := findUserNutritionist(user.ID)
	if err != nil {
		logger.Errorf("error loading nutritionist link (user=%d): %v", user.ID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading chat")
		return chat.PairKey{}, false, false
	}

	return chat.PairKey{NutritionistID: link.NutritionistID, PatientID: user.ID}, linked, true
}

// requirePatientChatPair é patientChatPair para o que só faz sentido com vínculo.
func requirePatientChatPair(ctx *gin.Context) (chat.PairKey, bool) {
	key, linked, ok := patientChatPair(ctx)
	if !ok {
		return chat.PairKey{}, false
	}
	if !linked {
		sendError(ctx, http.StatusNotFound, "nutritionist not found")
		return chat.PairKey{}, false
	}

	return key, true
}

// nutritionistChatPair resolve a conversa com o paciente da rota, se ele for
// deste nutricionista. Paciente alheio responde 404, como no resto da API.
func nutritionistChatPair(ctx *gin.Context) (chat.PairKey, bool) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return chat.PairKey{}, false
	}

	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return chat.PairKey{}, false
	}

	return chat.PairKey{NutritionistID: nutritionist.ID, PatientID: patientID}, true
}

func parseChatMessageID(ctx *gin.Context) (uint, bool) {
	messageID, err := strconv.ParseUint(ctx.Param("messageId"), 10, 32)
	if err != nil || messageID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid message id")
		return 0, false
	}

	return uint(messageID), true
}

func bindChatText(ctx *gin.Context) (string, bool) {
	var request schemas.ChatMessageRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return "", false
	}

	text, err := normalizeChatText(request.Text)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return "", false
	}

	return text, true
}

// ---------------------------------------------------------------------------
// HTTP: comportamento comum aos dois lados
// ---------------------------------------------------------------------------

func respondChatList(ctx *gin.Context, key chat.PairKey, viewer schemas.ChatSender) {
	items, err := listChatTimeline(key, viewer)
	if err != nil {
		logger.Errorf("error listing chat (nutritionist=%d patient=%d): %v", key.NutritionistID, key.PatientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing chat")
		return
	}

	sendSuccess(ctx, items)
}

func respondChatUnread(ctx *gin.Context, key chat.PairKey, viewer schemas.ChatSender) {
	unread, err := countChatUnread(key, viewer)
	if err != nil {
		logger.Errorf("error counting unread chat (nutritionist=%d patient=%d): %v", key.NutritionistID, key.PatientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading chat status")
		return
	}

	sendSuccess(ctx, schemas.ChatUnreadResponse{HasNutritionist: true, UnreadCount: unread})
}

// respondChatRead não avisa a conversa: não há recibo de leitura, e o outro lado
// não tem o que atualizar. Do lado do nutricionista avisa só o canal dele, para
// outras abas abertas tirarem o badge.
func respondChatRead(ctx *gin.Context, key chat.PairKey, viewer schemas.ChatSender) {
	if err := markChatRead(key, viewer, services.GetCurrentTime()); err != nil {
		logger.Errorf("error marking chat as read (nutritionist=%d patient=%d): %v", key.NutritionistID, key.PatientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error marking chat as read")
		return
	}

	if viewer == schemas.ChatSenderNutritionist {
		chatHub.Publish(chat.InboxKey(key.NutritionistID))
	}

	sendSuccess(ctx, gin.H{"message": "chat marked as read"})
}

func respondChatSend(ctx *gin.Context, key chat.PairKey, sender schemas.ChatSender) {
	text, ok := bindChatText(ctx)
	if !ok {
		return
	}

	message, err := createChatMessage(key, sender, text, services.GetCurrentTime())
	if err != nil {
		logger.Errorf("error saving chat message (nutritionist=%d patient=%d): %v", key.NutritionistID, key.PatientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving message")
		return
	}

	publishChatChange(key, sender)
	sendSuccess(ctx, chatItemFromMessage(message, sender))
}

func respondChatUpdate(ctx *gin.Context, key chat.PairKey, sender schemas.ChatSender) {
	messageID, ok := parseChatMessageID(ctx)
	if !ok {
		return
	}

	text, ok := bindChatText(ctx)
	if !ok {
		return
	}

	message, err := updateChatMessage(key, sender, messageID, text, services.GetCurrentTime())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		sendError(ctx, http.StatusNotFound, "message not found")
		return
	}
	if err != nil {
		logger.Errorf("error updating chat message (id=%d): %v", messageID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating message")
		return
	}

	publishChatChange(key, sender)
	sendSuccess(ctx, chatItemFromMessage(message, sender))
}

func respondChatDelete(ctx *gin.Context, key chat.PairKey, sender schemas.ChatSender) {
	messageID, ok := parseChatMessageID(ctx)
	if !ok {
		return
	}

	err := deleteChatMessage(key, sender, messageID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		sendError(ctx, http.StatusNotFound, "message not found")
		return
	}
	if err != nil {
		logger.Errorf("error deleting chat message (id=%d): %v", messageID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting message")
		return
	}

	publishChatChange(key, sender)
	sendSuccess(ctx, gin.H{"message": "message deleted"})
}

// publishChatChange avisa quem está com a conversa aberta e, quando quem mexeu
// foi o paciente, o canal do nutricionista (badges da listagem e do detalhe).
func publishChatChange(key chat.PairKey, sender schemas.ChatSender) {
	chatHub.Publish(key)
	if sender == schemas.ChatSenderPatient {
		chatHub.Publish(chat.InboxKey(key.NutritionistID))
	}
}

// streamEvents mantém a conexão SSE aberta até o cliente sumir, mandando um
// evento "changed" a cada aviso do hub no canal key (uma conversa ou o canal do
// nutricionista).
//
// Não usa ctx.Stream do gin: ele depende do CloseNotifier, que está
// deprecated. O fim da conexão chega pelo contexto da requisição, que o
// net/http cancela quando o cliente desconecta — é o que encerra o loop e tira a
// conexão do hub. Nenhuma conexão com o banco fica presa aqui: a autorização
// terminou antes.
//
// Depende de o servidor não ter WriteTimeout (router.Run não define um): com
// ele, toda conexão SSE cairia ao atingir o prazo.
func streamEvents(ctx *gin.Context, key chat.PairKey) {
	events, unsubscribe := chatHub.Subscribe(key)
	defer unsubscribe()

	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	// Proxy nginx na frente: sem isto ele acumula a resposta e nada chega.
	ctx.Header("X-Accel-Buffering", "no")
	ctx.Status(http.StatusOK)
	// Os headers precisam sair já: o EventSource só dispara `open` quando chegam.
	ctx.Writer.Flush()

	heartbeat := time.NewTicker(chatHeartbeat)
	defer heartbeat.Stop()

	done := ctx.Request.Context().Done()
	for {
		select {
		case <-done:
			return
		case <-events:
			ctx.SSEvent("changed", gin.H{})
		case <-heartbeat.C:
			// Comentário SSE: mantém a conexão viva sem gerar evento no cliente.
			if _, err := ctx.Writer.WriteString(": ping\n\n"); err != nil {
				return
			}
		}

		ctx.Writer.Flush()
		// Erro de escrita no SSEvent vira Abort dentro do Render.
		if ctx.IsAborted() {
			return
		}
	}
}

// ---------------------------------------------------------------------------
// HTTP: paciente
// ---------------------------------------------------------------------------

// ListMyChatHandler devolve a conversa do paciente. Sem nutricionista a lista é
// vazia, não um erro: a tela mostra o estado vazio.
func ListMyChatHandler(ctx *gin.Context) {
	key, linked, ok := patientChatPair(ctx)
	if !ok {
		return
	}
	if !linked {
		sendSuccess(ctx, make([]ChatItem, 0))
		return
	}

	respondChatList(ctx, key, schemas.ChatSenderPatient)
}

// GetMyChatUnreadHandler alimenta o ícone da home: se há nutricionista e quanto
// há para ler, numa requisição só.
func GetMyChatUnreadHandler(ctx *gin.Context) {
	key, linked, ok := patientChatPair(ctx)
	if !ok {
		return
	}
	if !linked {
		sendSuccess(ctx, schemas.ChatUnreadResponse{})
		return
	}

	respondChatUnread(ctx, key, schemas.ChatSenderPatient)
}

func MarkMyChatReadHandler(ctx *gin.Context) {
	if key, ok := requirePatientChatPair(ctx); ok {
		respondChatRead(ctx, key, schemas.ChatSenderPatient)
	}
}

func StreamMyChatHandler(ctx *gin.Context) {
	if key, ok := requirePatientChatPair(ctx); ok {
		streamEvents(ctx, key)
	}
}

func SendMyChatMessageHandler(ctx *gin.Context) {
	if key, ok := requirePatientChatPair(ctx); ok {
		respondChatSend(ctx, key, schemas.ChatSenderPatient)
	}
}

func UpdateMyChatMessageHandler(ctx *gin.Context) {
	if key, ok := requirePatientChatPair(ctx); ok {
		respondChatUpdate(ctx, key, schemas.ChatSenderPatient)
	}
}

func DeleteMyChatMessageHandler(ctx *gin.Context) {
	if key, ok := requirePatientChatPair(ctx); ok {
		respondChatDelete(ctx, key, schemas.ChatSenderPatient)
	}
}

// ---------------------------------------------------------------------------
// HTTP: nutricionista
// ---------------------------------------------------------------------------

func ListPatientChatHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatList(ctx, key, schemas.ChatSenderNutritionist)
	}
}

func GetPatientChatUnreadHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatUnread(ctx, key, schemas.ChatSenderNutritionist)
	}
}

func MarkPatientChatReadHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatRead(ctx, key, schemas.ChatSenderNutritionist)
	}
}

func StreamPatientChatHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		streamEvents(ctx, key)
	}
}

func SendPatientChatMessageHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatSend(ctx, key, schemas.ChatSenderNutritionist)
	}
}

func UpdatePatientChatMessageHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatUpdate(ctx, key, schemas.ChatSenderNutritionist)
	}
}

func DeletePatientChatMessageHandler(ctx *gin.Context) {
	if key, ok := nutritionistChatPair(ctx); ok {
		respondChatDelete(ctx, key, schemas.ChatSenderNutritionist)
	}
}
