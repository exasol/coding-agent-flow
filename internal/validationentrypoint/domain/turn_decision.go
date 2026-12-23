package domain

import (
	"encoding/json"
	"slices"
	"strconv"
)

// MaximumReasonSize limits the reason, in bytes, so the hook response and the agent prompt stay small.
const MaximumReasonSize = 1 << 10

// unknownValidation stands for a Validation Name that no validator of CAF has, such as a name from .caf.yaml.
const unknownValidation = "unknown validation"

// TargetProjectErrorCode is the error code of a failed Target Project search.
const TargetProjectErrorCode = "E-CAF-14"

// omissionReserve is room for the line that counts the results left out of the reason.
const omissionReserve = len("\n- and 1000000 more results")

// TurnAction tells the coding agent whether it may end its turn.
type TurnAction string

const (
	// EndTurn lets the coding agent end its turn.
	EndTurn TurnAction = "end_turn"
	// ContinueTurn asks the coding agent to continue its turn with the reason.
	ContinueTurn TurnAction = "continue_turn"
)

// TurnDecision is the result of the Agent Turn Validator: the action and the reason.
type TurnDecision struct {
	action TurnAction
	reason string
}

// NewTurnDecision decides from the Validation Report: pass and not_applicable end the turn, finding and tool_failure
// continue it. The reason becomes the agent prompt, so it lists each finding and tool_failure result by its status and
// code, names only the knownValidations, and stays within MaximumReasonSize.
func NewTurnDecision(event StopEvent, report ValidationReport, knownValidations []string) TurnDecision {
	// [impl -> req~agent-turn-validation~2]
	var problems []string
	for _, result := range report.Results() {
		if status := result.Status(); status == Finding || status == ToolFailure {
			name := result.Validation()
			if !slices.Contains(knownValidations, name) {
				name = unknownValidation
			}
			problems = append(problems, "- "+name+": "+string(status)+" "+result.Code())
		}
	}
	if report.Status() == Pass || report.Status() == NotApplicable {
		return TurnDecision{action: EndTurn}
	}
	reason := limitedReason(problems)
	if len(problems) == 0 {
		reason = "CAF validation reports " + string(report.Status()) + "."
	}
	return TurnDecision{action: continueUnlessActive(event.ContinuationActive()), reason: reason}
}

// limitedReason lists the problems while they fit into MaximumReasonSize and counts the rest.
func limitedReason(problems []string) string {
	// [impl -> dsn~turn-decision-reason-size~1]
	reason := "CAF validation reports problems:"
	for index, problem := range problems {
		if len(reason)+len("\n")+len(problem)+omissionReserve > MaximumReasonSize {
			return reason + "\n- and " + strconv.Itoa(len(problems)-index) + " more results"
		}
		reason += "\n" + problem
	}
	return reason
}

// NewFailedTurnDecision decides on a Validation Runner error with the given error code, such as E-CAF-5: it continues the
// turn, and the reason names the code.
func NewFailedTurnDecision(event StopEvent, errorCode string) TurnDecision {
	return failedTurnDecision(event.ContinuationActive(), errorCode)
}

// Decides on a failed Target Project search in the same way as a Validation Runner error with TargetProjectErrorCode.
// continuationActive comes from the Stop Hook.
func NewTargetProjectFailedTurnDecision(continuationActive bool) TurnDecision {
	return failedTurnDecision(continuationActive, TargetProjectErrorCode)
}

func failedTurnDecision(continuationActive bool, errorCode string) TurnDecision {
	// [impl -> req~agent-turn-validation~2]
	reason := "CAF could not run the validations."
	if errorCode != "" {
		reason = "CAF could not run the validations: " + errorCode + "."
	}
	return TurnDecision{action: continueUnlessActive(continuationActive), reason: reason}
}

// Ends the turn when the start directory belongs to no Target Project, so CAF has nothing to validate.
func NewNoTargetProjectTurnDecision() TurnDecision {
	return TurnDecision{action: EndTurn}
}

// continueUnlessActive returns ContinueTurn, or EndTurn when the turn already continued because of a Stop Hook, so CAF
// sends at most one Continuation Request per Agent Turn.
func continueUnlessActive(continuationActive bool) TurnAction {
	// [impl -> req~agent-continuation-limit~1]
	// [impl -> dsn~continuation-limit~1]
	if continuationActive {
		return EndTurn
	}
	return ContinueTurn
}

// Action is end_turn or continue_turn; the zero value ends the turn.
func (decision TurnDecision) Action() TurnAction {
	if decision.action == "" {
		return EndTurn
	}
	return decision.action
}

// Reason names the status and the code of each finding and tool_failure result with its Validation Name, or "unknown
// validation" for a name that no CAF validator has, or the error code of a Validation Runner error. It is empty when
// validation passes.
func (decision TurnDecision) Reason() string {
	return decision.reason
}

// turnDecisionResponse is the JSON form of TurnDecision.
type turnDecisionResponse struct {
	Action TurnAction `json:"action"`
	Reason string     `json:"reason"`
}

// MarshalJSON writes the fields action and reason.
func (decision TurnDecision) MarshalJSON() ([]byte, error) {
	return json.Marshal(turnDecisionResponse{Action: decision.Action(), Reason: decision.reason})
}
