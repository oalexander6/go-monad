package monad

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type testStep struct {
	DoErr      error
	UndoErr    error
	DoCalled   bool
	UndoCalled bool
}

func (t *testStep) Do() error {
	t.DoCalled = true
	return t.DoErr
}

func (t *testStep) Undo() error {
	t.UndoCalled = true
	return t.UndoErr
}

func TestNew(t *testing.T) {
	m := New()

	assert.NotNil(t, m.steps)
	assert.Len(t, m.steps, 0)
}

func TestAddStep(t *testing.T) {
	m := New()

	doErr := errors.New(uuid.NewString())
	m.AddStep(&testStep{DoErr: doErr})

	assert.Len(t, m.steps, 1)
	assert.ErrorIs(t, m.steps[0].Do(), doErr)

	doErr2 := errors.New(uuid.NewString())
	m.AddStep(&testStep{DoErr: doErr2})

	assert.Len(t, m.steps, 2)
	assert.ErrorIs(t, m.steps[0].Do(), doErr)
	assert.ErrorIs(t, m.steps[1].Do(), doErr2)
}

func TestRun(t *testing.T) {
	t.Run("All Do calls pass", func(t *testing.T) {
		m := New()
		s1 := &testStep{}
		s2 := &testStep{}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.Run()
		assert.NoError(t, err)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("First Do call fails", func(t *testing.T) {
		m := New()
		s1DoErr := errors.New(uuid.NewString())
		s1 := &testStep{DoErr: s1DoErr}
		s2 := &testStep{}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.Run()
		assert.ErrorIs(t, err, s1DoErr)
		assert.ErrorIs(t, err, ErrDo)
		assert.True(t, s1.DoCalled)
		assert.False(t, s2.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("Last Do call fails", func(t *testing.T) {
		m := New()
		s2DoErr := errors.New(uuid.NewString())
		s1 := &testStep{}
		s2 := &testStep{DoErr: s2DoErr}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.Run()
		assert.ErrorIs(t, err, s2DoErr)
		assert.ErrorIs(t, err, ErrDo)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.True(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("First Undo call fails", func(t *testing.T) {
		m := New()
		s2UndoErr := errors.New(uuid.NewString())
		s1 := &testStep{}
		s2 := &testStep{UndoErr: s2UndoErr}
		s3 := &testStep{DoErr: errors.New(uuid.NewString())}
		m.AddStep(s1)
		m.AddStep(s2)
		m.AddStep(s3)

		err := m.Run()
		assert.ErrorIs(t, err, s3.DoErr)
		assert.ErrorIs(t, err, s2UndoErr)
		assert.ErrorIs(t, err, ErrUndo)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.True(t, s3.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.True(t, s2.UndoCalled)
		assert.False(t, s3.UndoCalled)
	})

	t.Run("Last Undo call fails", func(t *testing.T) {
		m := New()
		s1UndoErr := errors.New(uuid.NewString())
		s1 := &testStep{UndoErr: s1UndoErr}
		s2 := &testStep{}
		s3 := &testStep{DoErr: errors.New(uuid.NewString())}
		m.AddStep(s1)
		m.AddStep(s2)
		m.AddStep(s3)

		err := m.Run()
		assert.ErrorIs(t, err, s3.DoErr)
		assert.ErrorIs(t, err, s1UndoErr)
		assert.ErrorIs(t, err, ErrUndo)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.True(t, s3.DoCalled)
		assert.True(t, s1.UndoCalled)
		assert.True(t, s2.UndoCalled)
		assert.False(t, s3.UndoCalled)
	})
}

func TestRunParallel(t *testing.T) {
	t.Run("All Do calls pass", func(t *testing.T) {
		m := New()
		s1 := &testStep{}
		s2 := &testStep{}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.RunParallel()
		assert.NoError(t, err)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("First Do call fails", func(t *testing.T) {
		m := New()
		s1DoErr := errors.New(uuid.NewString())
		s1 := &testStep{DoErr: s1DoErr}
		s2 := &testStep{}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.RunParallel()
		assert.ErrorIs(t, err, ErrDo)
		assert.ErrorIs(t, err, s1DoErr)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.True(t, s2.UndoCalled)
	})

	t.Run("Second Do call fails", func(t *testing.T) {
		m := New()
		s2DoErr := errors.New(uuid.NewString())
		s1 := &testStep{}
		s2 := &testStep{DoErr: s2DoErr}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.RunParallel()
		assert.ErrorIs(t, err, ErrDo)
		assert.ErrorIs(t, err, s2DoErr)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.True(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("All Do calls fail", func(t *testing.T) {
		m := New()
		s1DoErr := errors.New(uuid.NewString())
		s2DoErr := errors.New(uuid.NewString())
		s1 := &testStep{DoErr: s1DoErr}
		s2 := &testStep{DoErr: s2DoErr}
		m.AddStep(s1)
		m.AddStep(s2)

		err := m.RunParallel()
		assert.ErrorIs(t, err, ErrDo)
		assert.ErrorIs(t, err, s1DoErr)
		assert.ErrorIs(t, err, s2DoErr)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.False(t, s1.UndoCalled)
		assert.False(t, s2.UndoCalled)
	})

	t.Run("First Undo call fails", func(t *testing.T) {
		m := New()
		s1UndoErr := errors.New(uuid.NewString())
		s3DoErr := errors.New(uuid.NewString())
		s1 := &testStep{UndoErr: s1UndoErr}
		s2 := &testStep{}
		s3 := &testStep{DoErr: s3DoErr}
		m.AddStep(s1)
		m.AddStep(s2)
		m.AddStep(s3)

		err := m.RunParallel()
		assert.ErrorIs(t, err, ErrDo)
		assert.ErrorIs(t, err, ErrUndo)
		assert.ErrorIs(t, err, s3DoErr)
		assert.ErrorIs(t, err, s1UndoErr)
		assert.True(t, s1.DoCalled)
		assert.True(t, s2.DoCalled)
		assert.True(t, s3.DoCalled)
		assert.True(t, s1.UndoCalled)
		assert.True(t, s2.UndoCalled)
		assert.False(t, s3.UndoCalled)
	})
}
