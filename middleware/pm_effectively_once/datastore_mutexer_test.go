package pm_effectively_once

import (
	"errors"
	"testing"

	"cloud.google.com/go/datastore"
)

func Test_datastoreMutexer_RunInTx(t *testing.T) {
	t.Parallel()

	dsClient, err := datastore.NewClient(t.Context(), "test")
	if err != nil {
		t.Fatalf("initialize datastore client failed: %v", err)
	}

	t.Run("an event with already processed id is not processed", func(t *testing.T) {
		t.Parallel()

		mutexer := NewDatastoreMutexer(randString(t, 20), dsClient)
		err := mutexer.RunInTx(t.Context(), "test", func() error {
			return nil
		})
		if err != nil {
			t.Errorf("datastoreMutexer.RunInTx is expected to return nil, but got err: %v", err)
		}

		var processed bool
		err = mutexer.RunInTx(t.Context(), "test", func() error {
			processed = true
			return nil
		})
		if err != nil {
			t.Errorf("datastoreMutexer.RunInTx is expected to return nil, but got err: %v", err)
		}
		if processed {
			t.Errorf("datastoreMutexer.RunInTx must discard an event with the already processed de-duplicate key")
		}
	})

	t.Run("when processing first event returns error, next event with same de-duplicate key is processed", func(t *testing.T) {
		t.Parallel()

		mutexer := NewDatastoreMutexer(randString(t, 20), dsClient)
		err := mutexer.RunInTx(t.Context(), "test", func() error {
			return errors.New("test")
		})
		if err == nil {
			t.Error("datastoreMutexer.RunInTx is expected to return err, but got nil")
		}

		var processed bool
		err = mutexer.RunInTx(t.Context(), "test", func() error {
			processed = true
			return nil
		})
		if err != nil {
			t.Errorf("datastoreMutexer.RunInTx is expected to return nil, but got err: %v", err)
		}
		if !processed {
			t.Errorf("datastoreMutexer.RunInTx must process an event with not processed id")
		}
	})
}
