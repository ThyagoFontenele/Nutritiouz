package handler

import (
	"errors"
	"github.com/ThyagoFontenele/Nutritiouz/chat"
	"net/http"
	"strconv"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// errAlreadyHasNutritionist sinaliza, de dentro de uma transação, que o vínculo
// não pode ser criado porque o usuário já tem um nutricionista. A resposta HTTP
// é montada por quem chama.
var errAlreadyHasNutritionist = errors.New("user already has a nutritionist")

func GetAuthedNutritionist(ctx *gin.Context) schemas.NutritionistResponse {
	nutritionist, _ := ctx.Get("nutritionist")
	data, _ := nutritionist.(schemas.NutritionistResponse)
	return data
}

// findUserNutritionist retorna o vínculo ativo do usuário. Um usuário tem no
// máximo um nutricionista — garantido pelo índice único
// unique_patient_nutritionist em NutritionistPatient(user_id). ok=false
// significa que o usuário não tem nutricionista.
func findUserNutritionist(userID uint) (link schemas.NutritionistPatient, ok bool, err error) {
	err = db.Table(tables.NutritionistPatient).
		Where("user_id = ?", userID).
		First(&link).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return link, false, nil
	}
	if err != nil {
		return link, false, err
	}

	return link, true, nil
}

// unlinkPatient desfaz o vínculo entre nutricionista e paciente.
//
// As prescrições (NutritionistPatientFood) daquele profissional saem junto,
// porque a busca de alimentos do paciente filtra a bridge só por patient_id —
// sem isso o ex-paciente continuaria vendo alimentos do profissional anterior.
// As substituições entre esses alimentos saem com eles.
// O feedback sobre as interações com a IA sai pelo mesmo motivo: é conteúdo que
// o paciente vê na própria tela, não prontuário.
// As consultas são preservadas como histórico clínico: a leitura delas já é
// barrada por verifyPatientOwnership enquanto não houver vínculo.
// As mensagens do chat também ficam (decisão de produto): toda leitura do chat
// exige o vínculo ativo, então ninguém as vê; se o mesmo par voltar a se
// vincular, a conversa reaparece.
func unlinkPatient(nutritionistID, patientID uint) error {
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.NutritionistPatientFood).
			Where("nutritionist_id = ? AND patient_id = ?", nutritionistID, patientID).
			Delete(&schemas.NutritionistPatientFood{}).Error; err != nil {
			return err
		}

		if err := deletePatientFoodSubstitutions(tx, nutritionistID, patientID); err != nil {
			return err
		}

		// O feedback não tem user_id próprio — chega ao paciente pela interação
		// que ele comenta, daí a subconsulta.
		if err := tx.Table(tables.AiHistoryFeedback).
			Where("nutritionist_id = ?", nutritionistID).
			Where("ai_history_id IN (?)",
				tx.Table(tables.UserAiHistory).Select("id").Where("user_id = ?", patientID)).
			Delete(&schemas.AiHistoryFeedback{}).Error; err != nil {
			return err
		}

		if err := deleteNutritionGoals(tx, nutritionistID, patientID); err != nil {
			return err
		}

		if err := deleteMealNotes(tx, nutritionistID, patientID); err != nil {
			return err
		}

		return tx.Table(tables.NutritionistPatient).
			Where("nutritionist_id = ? AND user_id = ?", nutritionistID, patientID).
			Delete(&schemas.NutritionistPatient{}).Error
	})
	if err != nil {
		return err
	}

	// Quem estiver com o chat aberto recarrega e encontra a conversa fechada.
	chatHub.Publish(chat.PairKey{NutritionistID: nutritionistID, PatientID: patientID})
	return nil
}

// CreatePatientHandler cria a conta do paciente já vinculada a quem está
// logado. É o caminho sem convite: quem cadastra a conta é, por definição, o
// profissional que vai acompanhá-la, e o paciente recebe o login já pronto das
// mãos dele. O vínculo continua reversível pelos dois lados —
// RemovePatientHandler e UnlinkNutritionistHandler.
func CreatePatientHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	request := validators.SaveUserRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if userEmailTaken(request.Email) {
		sendError(ctx, http.StatusBadRequest, "this email already registered")
		return
	}

	user, err := newUserFromRequest(request)
	if err != nil {
		if errors.Is(err, errInvalidBirthDate) {
			sendError(ctx, http.StatusBadRequest, "error parsing birthDate")
			return
		}

		logger.Errorf("error building patient: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	// Conta e vínculo nascem juntos: uma conta órfã de nutricionista seria
	// indistinguível de um auto-cadastro e ficaria fora da lista de pacientes,
	// sem ninguém para reparar o vínculo.
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.User).Create(&user).Error; err != nil {
			return err
		}

		if err := recordWeight(tx, user.ID, user.Weight, schemas.WeightEntryInitial, user.CreatedAt); err != nil {
			return err
		}

		link := schemas.NutritionistPatient{
			NutritionistID: nutritionist.ID,
			UserID:         user.ID,
			CreatedAt:      services.GetCurrentTime(),
		}

		if err := tx.Table(tables.NutritionistPatient).Create(&link).Error; err != nil {
			return err
		}

		// Um e-mail sem conta pode ter convites pendentes de antes (o usuário
		// existia e foi excluído). Com o vínculo firmado nenhum deles poderia
		// mais ser aceito — recusa automática para não deixá-los mortos na fila
		// do paciente, mesmo caminho do RespondInviteHandler.
		return tx.Table(tables.PatientInvite).
			Where("user_email = ? AND status = ?", user.Email, schemas.InvitePending).
			Update("status", schemas.InviteRejected).Error
	})

	if err != nil {
		logger.Errorf("error creating patient: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating patient")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}

func ListPatientsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	var patients = make([]schemas.UserResponse, 0)

	err := db.Table(tables.NutritionistPatient+" np").
		Select("u.id, u.name, u.email, u.height, u.weight, u.gender, u.diet_type, u.activity_level, u.goal, u.calories_burned, u.allergies, u.country, u.birth_date, u.created_at").
		Joins("JOIN "+tables.User+" u ON u.id = np.user_id").
		Where("np.nutritionist_id = ?", nutritionist.ID).
		Scan(&patients).Error

	if err != nil {
		logger.Errorf("error listing patients: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing patients")
		return
	}

	sendSuccess(ctx, patients)
}

// RemovePatientHandler desfaz o vínculo pelo lado do nutricionista, liberando
// o paciente para aceitar o convite de outro profissional.
func RemovePatientHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}

	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	if err := unlinkPatient(nutritionist.ID, patientID); err != nil {
		logger.Errorf("error removing patient: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error removing patient")
		return
	}

	sendSuccess(ctx, gin.H{"message": "patient removed"})
}

// GetMyNutritionistHandler retorna o nutricionista do usuário logado, ou null
// quando ele não tem nenhum.
func GetMyNutritionistHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	link, linked, err := findUserNutritionist(user.ID)
	if err != nil {
		logger.Errorf("error loading nutritionist link: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading nutritionist")
		return
	}

	if !linked {
		sendSuccess(ctx, nil)
		return
	}

	var nutritionist schemas.Nutritionist
	if err := db.Table(tables.Nutritionist).First(&nutritionist, "id = ?", link.NutritionistID).Error; err != nil {
		logger.Errorf("error loading nutritionist: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading nutritionist")
		return
	}

	sendSuccess(ctx, nutritionist.ToResponse())
}

// UnlinkNutritionistHandler desfaz o vínculo pelo lado do paciente.
func UnlinkNutritionistHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	link, linked, err := findUserNutritionist(user.ID)
	if err != nil {
		logger.Errorf("error loading nutritionist link: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error unlinking nutritionist")
		return
	}

	if !linked {
		sendError(ctx, http.StatusNotFound, "you don't have a nutritionist")
		return
	}

	if err := unlinkPatient(link.NutritionistID, user.ID); err != nil {
		logger.Errorf("error unlinking nutritionist: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error unlinking nutritionist")
		return
	}

	sendSuccess(ctx, gin.H{"message": "nutritionist unlinked"})
}

func SendInviteHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	var payload struct {
		Email string `json:"email"`
	}

	if err := ctx.ShouldBindJSON(&payload); err != nil || payload.Email == "" {
		sendError(ctx, http.StatusBadRequest, "email is required")
		return
	}

	var user schemas.User
	if err := db.Table(tables.User).Where("email = ?", payload.Email).First(&user).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "no user found with this email")
		return
	}

	// Um usuário só pode ter um nutricionista: nem faz sentido convidar quem já
	// está vinculado, seja a mim ou a outro profissional.
	link, linked, err := findUserNutritionist(user.ID)
	if err != nil {
		logger.Errorf("error checking patient link: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating invite")
		return
	}

	if linked {
		if link.NutritionistID == nutritionist.ID {
			sendError(ctx, http.StatusBadRequest, "this user is already your patient")
		} else {
			sendError(ctx, http.StatusConflict, "this user already has a nutritionist")
		}
		return
	}

	// Check if there's already a pending invite
	var existingInvite schemas.PatientInvite
	if err := db.Table(tables.PatientInvite).
		Where("nutritionist_id = ? AND user_email = ? AND status = ?", nutritionist.ID, payload.Email, schemas.InvitePending).
		First(&existingInvite).Error; err == nil {
		sendError(ctx, http.StatusBadRequest, "an invite is already pending for this user")
		return
	}

	invite := schemas.PatientInvite{
		NutritionistID: nutritionist.ID,
		UserEmail:      payload.Email,
		Status:         schemas.InvitePending,
		CreatedAt:      services.GetCurrentTime(),
	}

	if err := db.Table(tables.PatientInvite).Create(&invite).Error; err != nil {
		logger.Errorf("error creating invite: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating invite")
		return
	}

	sendSuccess(ctx, invite)
}

func GetPendingInvitesHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	var invites []schemas.PatientInviteResponse = make([]schemas.PatientInviteResponse, 0)

	err := db.Table(tables.PatientInvite+" pi").
		Select("pi.id, pi.nutritionist_id, n.name as nutritionist_name, pi.status, pi.created_at").
		Joins("JOIN "+tables.Nutritionist+" n ON n.id = pi.nutritionist_id").
		Where("pi.user_email = ? AND pi.status = ?", user.Email, schemas.InvitePending).
		Scan(&invites).Error

	if err != nil {
		logger.Errorf("error listing invites: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing invites")
		return
	}

	sendSuccess(ctx, invites)
}

func RespondInviteHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	idParam := ctx.Param("id")
	inviteID, err := strconv.Atoi(idParam)
	if err != nil || inviteID <= 0 {
		sendError(ctx, http.StatusBadRequest, "invalid invite id")
		return
	}

	var payload struct {
		Accept bool `json:"accept"`
	}

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	var invite schemas.PatientInvite
	if err := db.Table(tables.PatientInvite).
		Where("id = ? AND user_email = ? AND status = ?", inviteID, user.Email, schemas.InvitePending).
		First(&invite).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "invite not found")
		return
	}

	if !payload.Accept {
		invite.Status = schemas.InviteRejected

		if err := db.Table(tables.PatientInvite).Save(&invite).Error; err != nil {
			logger.Errorf("error updating invite: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error updating invite")
			return
		}

		sendSuccess(ctx, invite)
		return
	}

	invite.Status = schemas.InviteAccepted

	// Criar o vínculo e marcar o convite andam juntos: se o Save falhasse
	// depois do insert, o paciente ficaria vinculado com o convite pendente e
	// o retry estouraria a chave primária.
	err = db.Transaction(func(tx *gorm.DB) error {
		var existing schemas.NutritionistPatient
		lookup := tx.Table(tables.NutritionistPatient).
			Where("user_id = ?", user.ID).
			First(&existing).Error

		if lookup == nil {
			return errAlreadyHasNutritionist
		}
		if !errors.Is(lookup, gorm.ErrRecordNotFound) {
			return lookup
		}

		np := schemas.NutritionistPatient{
			NutritionistID: invite.NutritionistID,
			UserID:         user.ID,
			CreatedAt:      services.GetCurrentTime(),
		}

		if err := tx.Table(tables.NutritionistPatient).Create(&np).Error; err != nil {
			// Corrida entre a checagem acima e o insert: quem garante de fato
			// é o índice único unique_patient_nutritionist.
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return errAlreadyHasNutritionist
			}
			return err
		}

		if err := tx.Table(tables.PatientInvite).Save(&invite).Error; err != nil {
			return err
		}

		// Com o vínculo firmado, nenhum outro convite pendente pode mais ser
		// aceito — recusa automática para não deixar convite morto na fila.
		return tx.Table(tables.PatientInvite).
			Where("user_email = ? AND status = ? AND id <> ?", user.Email, schemas.InvitePending, invite.ID).
			Update("status", schemas.InviteRejected).Error
	})

	if err != nil {
		if errors.Is(err, errAlreadyHasNutritionist) {
			sendError(ctx, http.StatusConflict, "you already have a nutritionist")
			return
		}

		logger.Errorf("error accepting invite: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error accepting invite")
		return
	}

	sendSuccess(ctx, invite)
}
