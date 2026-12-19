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

// [START spanner_create_clients]
// [START spanner_postgresql_create_clients]

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
	database "cloud.google.com/go/spanner/admin/database/apiv1"
)

// createClients creates a Spanner DatabaseAdminClient (for DDL and database
// administration) and a Spanner data Client (for reads, writes, and queries),
// and closes both before returning.
//
// Parameters:
//   - db: Full database resource name in the format
//     "projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>".
//
// Errors and recovery:
//   - Malformed database resource name: spanner.NewClient validates db locally
//     and returns a non-gRPC error. Recovery: pass a fully qualified database
//     resource name.
//   - Missing Application Default Credentials: client creation fails before
//     making RPCs. Recovery: configure ADC and grant roles/spanner.databaseUser
//     (or roles/spanner.databaseAdmin for DDL) before running operations.
func createClients(w io.Writer, db string) error {
	if db == "" {
		return fmt.Errorf(
			"invalid database id: expected projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>",
		)
	}
	ctx := context.Background()

	adminClient, err := database.NewDatabaseAdminClient(ctx)
	if err != nil {
		return fmt.Errorf("database.NewDatabaseAdminClient: %w", err)
	}
	defer adminClient.Close()

	dataClient, err := spanner.NewClient(ctx, db)
	if err != nil {
		return fmt.Errorf("spanner.NewClient: %w", err)
	}
	defer dataClient.Close()

	_ = adminClient
	_ = dataClient

	return nil
}

// [END spanner_postgresql_create_clients]
// [END spanner_create_clients]
