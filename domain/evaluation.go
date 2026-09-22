package domain

type Verdict string

const (
	VerdictAllow  Verdict = "ALLOW"
	VerdictReview Verdict = "REVIEW"
	VerdictReject Verdict = "REJECT"
)

type EvaluationResult struct {
	Verdict     Verdict        `json:"verdict"`
	RiskScore   int            `json:"risk_score"`
	RuleResults map[string]int `json:"rule_results"`
}
