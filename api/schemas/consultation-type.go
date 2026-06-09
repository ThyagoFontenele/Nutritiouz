package schemas

type ConsultationStatus uint8

const (
	ConsultationInProgress ConsultationStatus = 1
	ConsultationFinished   ConsultationStatus = 2
)
