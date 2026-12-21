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

// [START spanner_postgresql_query_data_with_new_column]

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"cloud.google.com/go/spanner"
	"google.golang.org/api/iterator"
)

// pgQueryNewColumn queries SingerId, AlbumId, and nullable MarketingBudget from
// Albums on a PostgreSQL-dialect database, decoding NULL with spanner.NullInt64.
// Unquoted PostgreSQL identifiers fold to lowercase, so row.ColumnByName uses
// lowercase names. Because there is no ORDER BY clause, row order is arbitrary.
func pgQueryNewColumn(w io.Writer, db string) error {
	ctx := context.Background()
	client, err := spanner.NewClient(ctx, db)
	if err != nil {
		return fmt.Errorf("spanner.NewClient: %w", err)
	}
	defer client.Close()

	stmt := spanner.Statement{SQL: `SELECT SingerId, AlbumId, MarketingBudget FROM Albums`}
	iter := client.Single().Query(ctx, stmt)
	defer iter.Stop()
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			return nil
		}
		if err != nil {
			return fmt.Errorf("iter.Next: %w", err)
		}
		var singerID, albumID int64
		var marketingBudget spanner.NullInt64
		if err := row.ColumnByName("singerid", &singerID); err != nil {
			return fmt.Errorf("row.ColumnByName(singerid): %w", err)
		}
		if err := row.ColumnByName("albumid", &albumID); err != nil {
			return fmt.Errorf("row.ColumnByName(albumid): %w", err)
		}
		if err := row.ColumnByName("marketingbudget", &marketingBudget); err != nil {
			return fmt.Errorf("row.ColumnByName(marketingbudget): %w", err)
		}
		budget := "NULL"
		if marketingBudget.Valid {
			budget = strconv.FormatInt(marketingBudget.Int64, 10)
		}
		fmt.Fprintf(w, "%d %d %s\n", singerID, albumID, budget)
	}
}

// [END spanner_postgresql_query_data_with_new_column]
