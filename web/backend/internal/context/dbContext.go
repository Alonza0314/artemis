package context

import "backend/logger"

type dbContextIE struct {
	dbType string
	dbPath string

	*logger.BackendLogger
}

// dbContext holds the storage chosen by db.type in config.yaml. It embeds
// DbIf, so every storage method (CreateUser, GetUserByID, ...) is reachable
// through SystemContext without a hand-written pass-through: adding a method
// only means adding it to DbIf and to each implementation.
type dbContext struct {
	DbIf

	*logger.BackendLogger
}

func newDbContext(dbContextIE *dbContextIE) (*dbContext, error) {
	db, err := newDb(dbContextIE.dbType, dbContextIE.dbPath)
	if err != nil {
		return nil, err
	}

	return &dbContext{
		DbIf: db,

		BackendLogger: dbContextIE.BackendLogger,
	}, nil
}

func (d *dbContext) release() {
	d.DbLog.Infoln("Release dbContext...")

	if err := d.DbIf.Release(); err != nil {
		d.DbLog.Errorf("Failed to release dbContext: %v", err)
	}

	d.DbLog.Infoln("dbContext released")
}
