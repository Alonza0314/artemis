package processor

import (
	"backend/config"
	"backend/internal/context"
	"backend/logger"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type ProcessorIE struct {
	// the manager seeded on first start
	Username string
	Password string

	JwtSecret    string
	JwtExpiresIn time.Duration
	// lifetime of refresh tokens
	JwtRefreshExpiresIn time.Duration

	// BackupMaxUncompressed is backend.backup.maxUncompressedSize: what a
	// restore reads from a zip at most, uncompressed; 0 takes the default
	BackupMaxUncompressed int64

	// Legal is backend.legal: the operator shown on the legal pages
	Legal config.LegalIE

	*context.SystemContext

	*logger.BackendLogger
}

type Processor struct {
	username string
	password string

	jwtSecret           string
	jwtExpiresIn        time.Duration
	jwtRefreshExpiresIn time.Duration

	bcryptCost int

	// zip-bomb limit of restores (see readBackup)
	backupMaxUncompressed int64

	// the operator shown on the legal pages (GET /api/legal)
	legal config.LegalIE

	// the maintenance lock in memory and the in-flight counter; a pointer,
	// since the backend embeds Processor by value
	maint *maintenance
	// the platform analytics in memory (see analytics.go)
	an *analytics

	*context.SystemContext

	*logger.BackendLogger
}

func NewProcessor(ie *ProcessorIE) *Processor {
	maxUncompressed := ie.BackupMaxUncompressed
	if maxUncompressed <= 0 {
		maxUncompressed = int64(config.DefaultBackup.WithDefaults().MaxUncompressedSize)
	}
	return &Processor{
		username: ie.Username,
		password: ie.Password,

		jwtSecret:           ie.JwtSecret,
		jwtExpiresIn:        ie.JwtExpiresIn,
		jwtRefreshExpiresIn: refreshExpiry(ie.JwtRefreshExpiresIn),

		bcryptCost: bcrypt.DefaultCost,

		backupMaxUncompressed: maxUncompressed,

		legal: ie.Legal,

		maint: newMaintenance(),
		an:    newAnalytics(),

		SystemContext: ie.SystemContext,

		BackendLogger: ie.BackendLogger,
	}
}

func (p *Processor) Release() {
	p.ProcLog.Infoln("Release processor...")

	p.stopAnalytics()

	p.SystemContext.Release()

	p.ProcLog.Infoln("Processor released")
}

func refreshExpiry(d time.Duration) time.Duration {
	if d <= 0 {
		return config.DefaultRefreshExpiresIn
	}
	return d
}
