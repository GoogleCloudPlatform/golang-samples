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

// pgWriteUsingDML inserts rows into Singers using one atomic PostgreSQL DML
// statement inside a read-write transaction. Output is written after commit
// because ReadWriteTransaction retries on codes.Aborted.
//
// Returns codes.AlreadyExists if any row already exists; no rows are inserted.
func pgWriteUsingDML(w io.Writer, db string) error {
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
