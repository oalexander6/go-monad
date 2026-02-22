package monad

import (
	"errors"
	"fmt"
)

var (
	ErrDo   = errors.New("error during do")
	ErrUndo = errors.New("error during undo")
)

type Step interface {
	Do() error
	Undo() error
}

// A monad is a collection of steps that can be done and undone.
type Monad struct {
	steps []Step
}

func New() *Monad {
	return &Monad{
		steps: []Step{},
	}
}

func NewWithSteps(steps []Step) *Monad {
	return &Monad{
		steps: steps,
	}
}

// Adds a step to the monad, steps will be done in the order they are added with AddStep.
func (m *Monad) AddStep(step Step) {
	m.steps = append(m.steps, step)
}

// Runs the steps serially. If any "do" step returns an error, the previous steps will be undone in the opposite order
// they were done in. If any undo step fails, Run will stop and return the original error in the
// "do" stage joined with the error from the "undo" stage. If all previous steps are undone
// successfully, only the original "do" stage error will be returned. Errors in the "do" stage
// will be detectable with `errors.Is(err, monad.ErrDo)` and "undo" stage errors with `errors.Is(err, monad.ErrUndo)`.
func (m *Monad) Run() error {
	for i, s := range m.steps {
		err := s.Do()

		if err != nil {
			doErr := fmt.Errorf("%w: step %d do failed: %w", ErrDo, i, err)

			for j := i - 1; j >= 0; j-- {
				err := m.steps[j].Undo()
				if err != nil {
					undoErr := fmt.Errorf("%w: step %d undo failed: %w", ErrUndo, j, err)
					return errors.Join(doErr, undoErr)
				}
			}

			return doErr
		}
	}

	return nil
}

type stepResult struct {
	Index int
	Error error
}

// Runs the steps in parallel. If any "do" step returns an error, all steps that did not return an error
// will be undone in parallel.
func (m *Monad) RunParallel() error {
	resultChan := make(chan stepResult)

	for i, s := range m.steps {
		go func() {
			err := s.Do()
			resultChan <- stepResult{Index: i, Error: err}
		}()
	}

	var err error
	successIndexes := []int{}
	for i := range len(m.steps) {
		result := <-resultChan
		if result.Error != nil {
			doErr := fmt.Errorf("%w: step %d do failed: %w", ErrDo, i, result.Error)
			err = errors.Join(err, doErr)
		} else {
			successIndexes = append(successIndexes, result.Index)
		}
	}

	if len(successIndexes) == len(m.steps) {
		return nil
	}

	for _, i := range successIndexes {
		go func() {
			err := m.steps[i].Undo()
			resultChan <- stepResult{Index: i, Error: err}
		}()
	}

	for range len(successIndexes) {
		result := <-resultChan
		if result.Error != nil {
			undoErr := fmt.Errorf("%w: step %d undo failed: %w", ErrUndo, result.Index, result.Error)
			err = errors.Join(err, undoErr)
		}
	}

	return err
}

// Convenient wrapper for constructing and running a new monad in one function call.
func RunSteps(steps []Step) error {
	m := NewWithSteps(steps)
	return m.Run()
}
