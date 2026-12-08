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

// [START spanner_postgresql_dml_getting_started_update]

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/spanner"
)

// pgWriteWithTransactionUsingDML atomically transfers 200000 of MarketingBudget
// from Album (SingerId=2, AlbumId=2) to Album (SingerId=1, AlbumId=1) using
// PostgreSQL DML ($1, $2, $3 bound as "p1", "p2", "p3") inside a read-write
// transaction.
//
// The transaction callback may run multiple times if Spanner aborts and retries
// due to contention, so output is written only after ReadWriteTransaction
// commits.
//
// Preconditions:
//   - db: Full database resource name
//     ("projects/<PROJECT>/instances/<INSTANCE>/databases/<DATABASE>").
//   - PostgreSQL Albums rows (1, 1) and (2, 2) exist with non-NULL
//     MarketingBudget values (populated by write, pgAddNewColumn, and update),
//     and Album (2, 2) has a MarketingBudget of at least 200000.
//
// Errors and recovery (inspect with spanner.ErrCode(err) or status.Code(err)):
//   - codes.NotFound: instance, database, table, column, or album row does not
//     exist. Recovery: run write, pgAddNewColumn, and update first.
//   - codes.InvalidArgument: schema mismatch or unbound parameter. Recovery:
//     verify Albums and MarketingBudget exist.
//   - Non-gRPC error: NULL MarketingBudget or insufficient budget (< 200000).
//     Recovery: run update to set MarketingBudget >= 200000 on Album (2, 2).
//   - codes.Aborted: retried automatically by client.ReadWriteTransaction.
func pgWriteWithTransactionUsingDML(w io.Writer, db string) error {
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

	const transferAmt = 200000
	_, err = client.ReadWriteTransaction(ctx, func(ctx context.Context, txn *spanner.ReadWriteTransaction) error {
		// getBudget returns the MarketingBudget for a record with a given singerID and albumID.
		// Albums PRIMARY KEY is (SingerId, AlbumId).
		getBudget := func(singerID, albumID int64) (int64, error) {
			key := spanner.Key{singerID, albumID}
			row, err := txn.ReadRow(ctx, "Albums", key, []string{"MarketingBudget"})
			if err != nil {
				return 0, fmt.Errorf("error reading marketing budget for singer_id=%v, album_id=%v: %w",
					singerID, albumID, err)
			}
			var budget spanner.NullInt64
			if err := row.Column(0, &budget); err != nil {
				return 0, fmt.Errorf("error decoding marketing budget for singer_id=%v, album_id=%v: %w",
					singerID, albumID, err)
			}
			if !budget.Valid {
				return 0, fmt.Errorf("column MarketingBudget is NULL for SingerId=%d, AlbumId=%d", singerID, albumID)
			}
			return budget.Int64, nil
		}
		// updateBudget updates the MarketingBudget for a record with a given singerID and albumID.
		updateBudget := func(singerID, albumID, albumBudget int64) error {
			stmt := spanner.Statement{
				SQL: `UPDATE Albums
					SET MarketingBudget = $1
					WHERE SingerId = $2 and AlbumId = $3`,
				Params: map[string]interface{}{
					"p1": albumBudget,
					"p2": singerID,
					"p3": albumID,
				},
			}
			if _, err := txn.Update(ctx, stmt); err != nil {
				return fmt.Errorf("txn.Update(SingerId=%d, AlbumId=%d): %w", singerID, albumID, err)
			}
			return nil
		}

		// Transfer the marketing budget from one album to another. By keeping the actions
		// in a single transaction, it ensures the movement is atomic.
		album2Budget, err := getBudget(2, 2)
		if err != nil {
			return err
		}
		// The transaction will only be committed if album2Budget >= transferAmt still holds
		// at commit time. Otherwise Spanner aborts and ReadWriteTransaction retries.
		if album2Budget < transferAmt {
			return fmt.Errorf(
				"insufficient MarketingBudget for SingerId=2, AlbumId=2: have %d, need %d",
				album2Budget, transferAmt,
			)
		}
		album1Budget, err := getBudget(1, 1)
		if err != nil {
			return err
		}
		if err = updateBudget(1, 1, album1Budget+transferAmt); err != nil {
			return err
		}
		if err = updateBudget(2, 2, album2Budget-transferAmt); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("client.ReadWriteTransaction: %w", err)
	}
	fmt.Fprintf(w, "Moved %d from Album2's MarketingBudget to Album1's.", transferAmt)
	return nil
}

// [END spanner_postgresql_dml_getting_started_update]
