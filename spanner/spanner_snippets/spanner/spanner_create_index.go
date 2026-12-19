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

// [START spanner_create_index]

import (
	"context"
	"fmt"
	"io"
	"time"

	database "cloud.google.com/go/spanner/admin/database/apiv1"
	adminpb "cloud.google.com/go/spanner/admin/database/apiv1/databasepb"
)

// addIndex creates the secondary index AlbumsByAlbumTitle on Albums(AlbumTitle).
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - The Albums table exists and the AlbumsByAlbumTitle index does not exist.
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance, database, or Albums table does not exist.
//     Recovery: run createDatabase (or pgCreateDatabase) first.
//   - codes.FailedPrecondition: AlbumsByAlbumTitle index already exists.
//     Recovery: skip this step or query INFORMATION_SCHEMA.INDEXES.
//   - context.DeadlineExceeded / codes.DeadlineExceeded: DDL operation
//     exceeded timeout. Recovery: retry with a longer context deadline.
func addIndex(ctx context.Context, w io.Writer, db string) error {
	if db == "" {
		return fmt.Errorf(
			"invalid database id: expected projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>",
		)
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}

	adminClient, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("database.NewDatabaseAdminClient: %w", err)
	}
	defer adminClient.Close()

	op, err := adminClient.UpdateDatabaseDdl(ctx, &adminpb.UpdateDatabaseDdlRequest{
		Database: db,
		Statements: []string{
			"CREATE INDEX AlbumsByAlbumTitle ON Albums(AlbumTitle)",
		},
	})
	if err != nil {
		return fmt.Errorf("adminClient.UpdateDatabaseDdl: %w", err)
	}
	if err := op.Wait(ctx); err != nil {
		return fmt.Errorf("op.Wait (UpdateDatabaseDdl): %w", err)
	}
	fmt.Fprintf(w, "Added index\n")
	return nil
}

// [END spanner_create_index]
