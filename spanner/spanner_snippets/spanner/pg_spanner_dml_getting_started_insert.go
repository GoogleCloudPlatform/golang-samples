// Copyright 2022 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package spanner

// [START spanner_postgresql_dml_getting_started_insert]

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
)

// pgWriteUsingDML inserts four rows into the Singers table using a PostgreSQL
// DML INSERT INTO statement inside a read-write transaction.
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - The PostgreSQL Singers table exists (created by pgCreateDatabase) and
//     does not already contain SingerId 12, 13, 14, or 15.
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance or database does not exist. Recovery: run
//     pgCreateDatabase first.
//   - codes.AlreadyExists: one or more SingerId rows (12-15) already exist; no
//     rows are inserted. Recovery: use unique SingerId values or delete existing
//     rows before retrying.
//   - codes.InvalidArgument: Singers table or columns do not exist. Recovery:
//     create the schema with pgCreateDatabase.
//   - codes.Aborted: retried automatically by client.ReadWriteTransaction.
func pgWriteUsingDML(w io.Writer, db string) error {
	if db == "" {
		return fmt.Errorf(
			"invalid database id: expected projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>",
		)
	}
	ctx := context.Background()
	client, err := spanner.NewClient(ctx, db)
	if err != nil {
		return fmt.Errorf("spanner.NewClient: %w", err)
	}
	defer client.Close()

	var rowCount int64
	_, err = client.ReadWriteTransaction(ctx, func(ctx context.Context, txn *spanner.ReadWriteTransaction) error {
		stmt := spanner.Statement{
			SQL: `INSERT INTO Singers (SingerId, FirstName, LastName) VALUES
				(12, 'Melissa', 'Garcia'),
				(13, 'Russell', 'Morales'),
				(14, 'Jacqueline', 'Long'),
				(15, 'Dylan', 'Shaw')`,
		}
		var updateErr error
		rowCount, updateErr = txn.Update(ctx, stmt)
		if updateErr != nil {
			return fmt.Errorf("txn.Update: %w", updateErr)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("client.ReadWriteTransaction: %w", err)
	}
	fmt.Fprintf(w, "%d record(s) inserted.\n", rowCount)
	return nil
}

// [END spanner_postgresql_dml_getting_started_insert]
