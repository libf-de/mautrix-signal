// mautrix-signal - A Matrix-signal puppeting bridge.
// Copyright (C) 2025 Tulir Asokan
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package upgrades

import (
	"context"

	"go.mau.fi/util/dbutil"
)

// Older builds of the stories fork shipped this table as v28, which collides with upstream's
// v28 (auth credential salt). Databases from those builds are already at v28 and skipped the
// upstream migration, so add the column here if it's missing and only create the table if needed.
var upgradeV29 = dbutil.WrapUpgrade(-1, 29, 13, "Store story distribution lists from the storage service", dbutil.TxnModeOn, func(ctx context.Context, db *dbutil.Database) (err error) {
	var exists bool
	if exists, err = db.ColumnExists(ctx, "signalmeow_device", "auth_credential_salt"); err != nil {
		return
	} else if !exists {
		if _, err = db.Exec(ctx, `ALTER TABLE signalmeow_device ADD COLUMN auth_credential_salt bytea`); err != nil {
			return
		}
	}
	_, err = db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS signalmeow_story_distribution_list (
			account_id      TEXT    NOT NULL,
			distribution_id TEXT    NOT NULL,
			name            TEXT    NOT NULL,
			allows_replies  BOOLEAN NOT NULL,
			is_block_list   BOOLEAN NOT NULL,
			recipients      jsonb   NOT NULL,
			deleted_at_ts   BIGINT  NOT NULL,

			PRIMARY KEY (account_id, distribution_id),
			CONSTRAINT signalmeow_story_distribution_list_device_fkey
				FOREIGN KEY (account_id) REFERENCES signalmeow_device (aci_uuid) ON DELETE CASCADE ON UPDATE CASCADE
		)
	`)
	return
})
