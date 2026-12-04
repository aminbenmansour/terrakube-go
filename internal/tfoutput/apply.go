package tfoutput

import (
	"strings"
)

// The apply step runs terraform without -json, so the structured apply view is
// derived after the step finishes from the plan's changes and the console lines
// terraform prints per resource. Live progress during the apply is not derived;
// the run page shows the log until the step is terminal.

const (
	applyStatusPending     = "pending"
	applyStatusApplying    = "applying"
	applyStatusReading     = "reading"
	applyStatusImporting   = "importing"
	applyStatusMoving      = "moving"
	applyStatusRefreshing  = "refreshing"
	applyStatusApplied     = "applied"
	applyStatusErrored     = "errored"
	applyStatusInterrupted = "interrupted"
	applyStatusNotStarted  = "not-started"
)

// applyChange is one entry of applyStructuredOutput: the plan's change fields
// plus the status and elapsed time the run page shows for the apply step.
type applyChange struct {
	planChange
	Status         string `json:"status"`
	ElapsedSeconds *int   `json:"elapsedSeconds,omitempty"`
}

// applyChangesFromLog seeds every planned resource change and replays the
// console output to recover which ones started, completed or never ran. Output
// changes are plan-only and are not part of the apply view.
func applyChangesFromLog(changes []planChange, log, stepStatus string) []applyChange {
	result := make([]applyChange, 0, len(changes))
	position := make(map[string]int, len(changes))
	for _, change := range changes {
		if change.IsOutputChange {
			continue
		}
		position[change.Address] = len(result)
		result = append(result, applyChange{planChange: change, Status: applyStatusPending})
	}

	for _, line := range strings.Split(log, "\n") {
		address, status, elapsed, ok := parseApplyLine(line)
		if !ok {
			continue
		}
		index, known := position[address]
		if !known {
			continue
		}
		if status != "" {
			result[index].Status = status
		}
		if elapsed != nil {
			result[index].ElapsedSeconds = elapsed
		}
	}

	reconcileApplyStatuses(result, stepStatus)
	return result
}

// parseApplyLine recognizes the per-resource lines terraform and tofu print
// during apply. Only lines for an address in the plan are used by the caller,
// so provider output that happens to look similar is ignored.
func parseApplyLine(line string) (address, status string, elapsed *int, ok bool) {
	line = strings.TrimSpace(line)
	separator := strings.Index(line, ": ")
	if separator <= 0 {
		return "", "", nil, false
	}
	address, rest := line[:separator], line[separator+2:]

	switch {
	case strings.HasPrefix(rest, "Creating..."),
		strings.HasPrefix(rest, "Modifying..."),
		strings.HasPrefix(rest, "Destroying..."):
		return address, applyStatusApplying, nil, true
	case strings.HasPrefix(rest, "Still creating..."),
		strings.HasPrefix(rest, "Still modifying..."),
		strings.HasPrefix(rest, "Still destroying..."):
		return address, applyStatusApplying, bracketElapsed(rest), true
	case strings.HasPrefix(rest, "Reading..."):
		return address, applyStatusReading, nil, true
	case strings.HasPrefix(rest, "Importing..."):
		return address, applyStatusImporting, nil, true
	case strings.HasPrefix(rest, "Moving..."):
		return address, applyStatusMoving, nil, true
	case strings.HasPrefix(rest, "Refreshing..."):
		return address, applyStatusRefreshing, nil, true
	}

	for _, prefix := range []string{
		"Creation complete after ",
		"Modifications complete after ",
		"Destruction complete after ",
		"Read complete after ",
		"Import complete after ",
		"Move complete after ",
		"Refresh complete after ",
	} {
		if strings.HasPrefix(rest, prefix) {
			return address, applyStatusApplied, secondsAfter(rest[len(prefix):]), true
		}
	}
	return "", "", nil, false
}

// secondsAfter reads the leading integer of a terraform duration such as
// "2s" or "1m30s". Only whole seconds are reported, as upstream does.
func secondsAfter(value string) *int {
	end := 0
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	if end == 0 {
		return nil
	}
	seconds := 0
	for _, digit := range value[:end] {
		seconds = seconds*10 + int(digit-'0')
	}
	return &seconds
}

// bracketElapsed reads the elapsed time of a progress line such as
// "Still creating... [10s elapsed]".
func bracketElapsed(value string) *int {
	open := strings.LastIndex(value, "[")
	if open < 0 {
		return nil
	}
	close := strings.Index(value[open:], " elapsed]")
	if close < 0 {
		return nil
	}
	return secondsAfter(value[open+1:])
}

// reconcileApplyStatuses applies the step's final status to whatever the log
// left unresolved: a successful apply applied everything, a failure errors the
// in-flight resource and leaves the rest unstarted, and a cancellation
// interrupts it.
func reconcileApplyStatuses(changes []applyChange, stepStatus string) {
	switch strings.ToLower(strings.TrimSpace(stepStatus)) {
	case "completed":
		for index := range changes {
			changes[index].Status = applyStatusApplied
		}
	case "failed":
		for index := range changes {
			switch changes[index].Status {
			case applyStatusPending:
				changes[index].Status = applyStatusNotStarted
			case applyStatusApplied:
			default:
				changes[index].Status = applyStatusErrored
			}
		}
	case "cancelled", "canceled":
		for index := range changes {
			switch changes[index].Status {
			case applyStatusPending:
				changes[index].Status = applyStatusNotStarted
			case applyStatusApplied:
			default:
				changes[index].Status = applyStatusInterrupted
			}
		}
	}
}
