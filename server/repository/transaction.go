package repository

import "database/sql"

// runInTransaction runs fn in a database transaction, committing if it returns
// no error and rolling back otherwise.
//
// Use it to replace a set of rows: without a transaction, concurrent requests
// can read the set between the DELETE and the INSERT and find it empty, which
// for roles and permissions makes an account look unprivileged.
//
// fn must run all of its queries on tx.
func runInTransaction(fn func(tx *sql.Tx) error) error {
	tx, err := GetDatabase().DB().Begin()
	if err != nil {
		return err
	}
	// A no-op once the transaction has been committed.
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// lockUser serializes concurrent replacements of one user's assignments until
// the transaction ends. Without it, two replacements running at once would not
// see each other's inserted rows and would leave the user with both sets.
func lockUser(tx *sql.Tx, userID string) error {
	_, err := tx.Exec("SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE", userID)
	return err
}
