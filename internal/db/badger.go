package db

import (
	"fmt"
	"log"

	"github.com/dgraph-io/badger/v4"
)

type BadgerDB struct {
	DB *badger.DB
}

func NewBadgerDB(path string) (*BadgerDB, error) {
	opts := badger.DefaultOptions(path)
	opts.Logger = nil // Disable default logger for cleaner output

	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open BadgerDB: %w", err)
	}

	log.Printf("BadgerDB initialized at: %s", path)
	return &BadgerDB{DB: db}, nil
}

func (b *BadgerDB) Close() error {
	return b.DB.Close()
}

// Set stores a key-value pair
func (b *BadgerDB) Set(key, value []byte) error {
	return b.DB.Update(func(txn *badger.Txn) error {
		return txn.Set(key, value)
	})
}

// Get retrieves a value by key
func (b *BadgerDB) Get(key []byte) ([]byte, error) {
	var value []byte
	err := b.DB.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		value, err = item.ValueCopy(nil)
		return err
	})
	return value, err
}

// Delete removes a key-value pair
func (b *BadgerDB) Delete(key []byte) error {
	return b.DB.Update(func(txn *badger.Txn) error {
		return txn.Delete(key)
	})
}

// Exists checks if a key exists
func (b *BadgerDB) Exists(key []byte) (bool, error) {
	err := b.DB.View(func(txn *badger.Txn) error {
		_, err := txn.Get(key)
		return err
	})
	if err == badger.ErrKeyNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// GetByPrefix retrieves all keys with a given prefix
func (b *BadgerDB) GetByPrefix(prefix []byte) (map[string][]byte, error) {
	results := make(map[string][]byte)

	err := b.DB.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.Prefix = prefix
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := item.Key()
			val, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}
			results[string(key)] = val
		}
		return nil
	})

	return results, err
}

// Batch performs multiple operations in a single transaction
func (b *BadgerDB) Batch(operations []func(*badger.Txn) error) error {
	return b.DB.Update(func(txn *badger.Txn) error {
		for _, op := range operations {
			if err := op(txn); err != nil {
				return err
			}
		}
		return nil
	})
}
