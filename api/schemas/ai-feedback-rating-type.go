package schemas

type AiFeedbackRating uint8

const (
	AiFeedbackLike    AiFeedbackRating = 1
	AiFeedbackDislike AiFeedbackRating = 2
)

// IsValid guards the enum at the edge. Like and dislike live in a single column
// precisely so they cannot both be set — there is no third valid value.
func (r AiFeedbackRating) IsValid() bool {
	return r == AiFeedbackLike || r == AiFeedbackDislike
}
