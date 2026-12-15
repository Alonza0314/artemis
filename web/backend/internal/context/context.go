package context

import "backend/logger"

type SystemContextIE struct {
	DbType string
	DbPath string

	*logger.BackendLogger
}

type SystemContext struct {
	*dbContext

	*logger.BackendLogger
}

func NewSystemContext(ie *SystemContextIE) *SystemContext {
	ctx, err := OpenSystemContext(ie)
	if err != nil {
		ie.BackendLogger.CtxLog.Errorf("Failed to create dbContext: %v", err)
		return nil
	}
	return ctx
}

// OpenSystemContext is NewSystemContext returning the error, e.g.
// ErrDbInUse (wrapped) when another process holds the database.
func OpenSystemContext(ie *SystemContextIE) (*SystemContext, error) {
	dbContext, err := newDbContext(&dbContextIE{
		dbType: ie.DbType,
		dbPath: ie.DbPath,

		BackendLogger: ie.BackendLogger,
	})
	if err != nil {
		return nil, err
	}

	return &SystemContext{
		dbContext: dbContext,

		BackendLogger: ie.BackendLogger,
	}, nil
}

func (ctx *SystemContext) Release() {
	ctx.CtxLog.Infoln("Release SystemContext...")

	ctx.dbContext.release()

	ctx.CtxLog.Infoln("SystemContext released")
}
