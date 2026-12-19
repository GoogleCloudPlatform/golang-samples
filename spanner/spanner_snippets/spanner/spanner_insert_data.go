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

// [START spanner_insert_data]

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
)

// write atomically inserts or updates sample rows in the Singers and Albums
// tables using InsertOrUpdate mutations. It prints no output on success.
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - The Singers and Albums tables exist (created by createDatabase or
//     pgCreateDatabase).
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance, database, or tables do not exist. Recovery: run
//     createDatabase (or pgCreateDatabase) first.
//   - Non-gRPC error: malformed database resource name (validated locally by
//     spanner.NewClient). Recovery: verify the full resource name format.
func write(w io.Writer, db string) error {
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

	singerColumns := []string{"SingerId", "FirstName", "LastName"}
	albumColumns := []string{"SingerId", "AlbumId", "AlbumTitle"}
	m := []*spanner.Mutation{
		spanner.InsertOrUpdate("Singers", singerColumns, []interface{}{1, "Marc", "Richards"}),
		spanner.InsertOrUpdate("Singers", singerColumns, []interface{}{2, "Catalina", "Smith"}),
		spanner.InsertOrUpdate("Singers", singerColumns, []interface{}{3, "Alice", "Trentor"}),
		spanner.InsertOrUpdate("Singers", singerColumns, []interface{}{4, "Lea", "Martin"}),
		spanner.InsertOrUpdate("Singers", singerColumns, []interface{}{5, "David", "Lomond"}),
		spanner.InsertOrUpdate("Albums", albumColumns, []interface{}{1, 1, "Total Junk"}),
		spanner.InsertOrUpdate("Albums", albumColumns, []interface{}{1, 2, "Go, Go, Go"}),
		spanner.InsertOrUpdate("Albums", albumColumns, []interface{}{2, 1, "Green"}),
		spanner.InsertOrUpdate("Albums", albumColumns, []interface{}{2, 2, "Forever Hold Your Peace"}),
		spanner.InsertOrUpdate("Albums", albumColumns, []interface{}{2, 3, "Terrified"}),
	}
	if _, err := client.Apply(ctx, m); err != nil {
		return fmt.Errorf("client.Apply: %w", err)
	}
	return nil
}

// [END spanner_insert_data]
