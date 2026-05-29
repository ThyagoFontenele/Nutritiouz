package handler

import (
	"net/http"
	"strconv"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
)

func GetAuthedNutritionist(ctx *gin.Context) schemas.NutritionistResponse {
	nutritionist, _ := ctx.Get("nutritionist")
	data, _ := nutritionist.(schemas.NutritionistResponse)
	return data
}

func ListPatientsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	var patients []schemas.UserResponse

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

	// Check if already a patient
	var existing schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, user.ID).
		First(&existing).Error; err == nil {
		sendError(ctx, http.StatusBadRequest, "this user is already your patient")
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

	if payload.Accept {
		invite.Status = schemas.InviteAccepted

		// Create the nutritionist-patient relationship
		np := schemas.NutritionistPatient{
			NutritionistID: invite.NutritionistID,
			UserID:         user.ID,
			CreatedAt:      services.GetCurrentTime(),
		}

		if err := db.Table(tables.NutritionistPatient).Create(&np).Error; err != nil {
			logger.Errorf("error creating patient relationship: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error accepting invite")
			return
		}
	} else {
		invite.Status = schemas.InviteRejected
	}

	if err := db.Table(tables.PatientInvite).Save(&invite).Error; err != nil {
		logger.Errorf("error updating invite: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating invite")
		return
	}

	sendSuccess(ctx, invite)
}
