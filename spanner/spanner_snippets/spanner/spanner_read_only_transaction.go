// Copyright 2020 Google LLC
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

// [START spanner_read_only_transaction]

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
)

// readOnlyTransaction runs a SQL query and a Read API call inside a single
// read-only transaction so both operations observe the same consistent snapshot
// of the Albums table. Always call ro.Close() to release transaction resources.
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - The Albums table exists with non-NULL AlbumTitle values (populated by
//     write).
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance, database, or Albums table does not exist.
//     Recovery: run createDatabase (or pgCreateDatabase) and write first.
//   - codes.InvalidArgument: Albums table or columns do not exist in the SQL
//     query. Recovery: create the schema before calling readOnlyTransaction.
func readOnlyTransaction(w io.Writer, db string) error {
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

	ro := client.ReadOnlyTransaction()
	defer ro.Close()

	// Run the SQL query inside an anonymous function so defer queryIter.Stop()
	// releases the first stream before the second read starts.
	if err := func() error {
		stmt := spanner.Statement{SQL: `SELECT SingerId, AlbumId, AlbumTitle FROM Albums`}
		queryIter := ro.Query(ctx, stmt)
		defer queryIter.Stop()
		for {
			row, err := queryIter.Next()
			if err == iterator.Done {
				return nil
			}
			if err != nil {
				return fmt.Errorf("queryIter.Next: %w", err)
			}
			var singerID int64
			var albumID int64
			var albumTitle string
			if err := row.Columns(&singerID, &albumID, &albumTitle); err != nil {
				return fmt.Errorf("row.Columns (query): %w", err)
			}
			fmt.Fprintf(w, "%d %d %s\n", singerID, albumID, albumTitle)
		}
	}(); err != nil {
		return err
	}

	readIter := ro.Read(ctx, "Albums", spanner.AllKeys(), []string{"SingerId", "AlbumId", "AlbumTitle"})
	defer readIter.Stop()
	for {
		row, err := readIter.Next()
		if err == iterator.Done {
			return nil
		}
		if err != nil {
			return fmt.Errorf("readIter.Next: %w", err)
		}
		var singerID int64
		var albumID int64
		var albumTitle string
		if err := row.Columns(&singerID, &albumID, &albumTitle); err != nil {
			return fmt.Errorf("row.Columns (read): %w", err)
		}
		fmt.Fprintf(w, "%d %d %s\n", singerID, albumID, albumTitle)
	}
}

// [END spanner_read_only_transaction]
