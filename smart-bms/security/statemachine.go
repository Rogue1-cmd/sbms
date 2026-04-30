package security

import (
	"log"
	"sync"
)

const maxFailedAttempts = 3

// State represents the current security state of the Control Room
type State int

const (
	StateNormal   State = iota // Normal operation
	StateLockdown              // Hard lockdown after 3 failed PINs
)

// OnLockdown is a callback triggered when lockdown is initiated
type OnLockdown func()

// StateMachine governs PIN validation and the 3-strike lockdown rule
type StateMachine struct {
	mu             sync.Mutex
	failedAttempts int
	state          State
	correctPIN     string
	onLockdown     OnLockdown
}

// New creates a StateMachine with the given correct PIN and lockdown callback
func New(correctPIN string, onLockdown OnLockdown) *StateMachine {
	return &StateMachine{
		correctPIN: correctPIN,
		onLockdown: onLockdown,
		state:      StateNormal,
	}
}

// PINResult is returned after each PIN attempt
type PINResult struct {
	Success  bool
	Lockdown bool   // true if this attempt triggered lockdown
	Message  string // human-readable outcome for the API response
}

// SubmitPIN processes a PIN attempt and returns the outcome
func (sm *StateMachine) SubmitPIN(pin string) PINResult {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Reject all input during lockdown
	if sm.state == StateLockdown {
		return PINResult{Success: false, Lockdown: true, Message: "System is locked down. Contact administrator."}
	}

	if pin == sm.correctPIN {
		sm.failedAttempts = 0 // reset on success
		log.Println("[Security] PIN accepted — access granted")
		return PINResult{Success: true, Message: "Entry Granted"}
	}

	// Wrong PIN
	sm.failedAttempts++
	log.Printf("[Security] Wrong PIN attempt %d/%d\n", sm.failedAttempts, maxFailedAttempts)

	if sm.failedAttempts >= maxFailedAttempts {
		sm.state = StateLockdown
		log.Println("[Security] LOCKDOWN INITIATED — 3 failed attempts")
		if sm.onLockdown != nil {
			go sm.onLockdown() // run in goroutine so we don't block under the lock
		}
		return PINResult{Success: false, Lockdown: true, Message: "Lockdown initiated. Administrator alerted."}
	}

	remaining := maxFailedAttempts - sm.failedAttempts
	return PINResult{
		Success: false,
		Message: "Wrong Attempt. " + itoa(remaining) + " attempt(s) remaining.",
	}
}

// IsLockedDown returns true if the system is currently in lockdown
func (sm *StateMachine) IsLockedDown() bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.state == StateLockdown
}

// Reset clears the lockdown — for admin use only
func (sm *StateMachine) Reset() {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.state = StateNormal
	sm.failedAttempts = 0
	log.Println("[Security] State machine reset by admin")
}

// small helper to avoid importing strconv just for one int→string
func itoa(n int) string {
	return string(rune('0' + n))
}
