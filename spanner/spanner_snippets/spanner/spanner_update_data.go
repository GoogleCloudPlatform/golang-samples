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

// [START spanner_update_data]
import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
)

// update atomically sets MarketingBudget on Albums rows (1, 1) and (2, 2)
// using Update mutations. It prints no output on success.
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - The MarketingBudget column exists (added by addNewColumn or
//     pgAddNewColumn) and both target Albums rows (1, 1) and (2, 2) exist
//     (inserted by write).
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance, database, table, MarketingBudget column, or
//     either target row does not exist; neither row is updated. Recovery: run
//     write and addNewColumn (or pgAddNewColumn) before calling update.
func update(w io.Writer, db string) error {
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

	cols := []string{"SingerId", "AlbumId", "MarketingBudget"}
	if _, err := client.Apply(ctx, []*spanner.Mutation{
		spanner.Update("Albums", cols, []interface{}{1, 1, 100000}),
		spanner.Update("Albums", cols, []interface{}{2, 2, 500000}),
	}); err != nil {
		return fmt.Errorf("client.Apply: %w", err)
	}
	return nil
}

// [END spanner_update_data]
