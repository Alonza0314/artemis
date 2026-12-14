package processor

import (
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

	*context.SystemContext

	*logger.BackendLogger
}

type Processor struct {
	username string
	password string

	jwtSecret    string
	jwtExpiresIn time.Duration

	bcryptCost int

	// the maintenance lock in memory and the in-flight counter; a pointer,
	// since the backend embeds Processor by value
	maint *maintenance

	*context.SystemContext

	*logger.BackendLogger
}

func NewProcessor(ie *ProcessorIE) *Processor {
	return &Processor{
		username: ie.Username,
		password: ie.Password,

		jwtSecret:    ie.JwtSecret,
		jwtExpiresIn: ie.JwtExpiresIn,

		bcryptCost: bcrypt.DefaultCost,

		maint: newMaintenance(),

		SystemContext: ie.SystemContext,

		BackendLogger: ie.BackendLogger,
	}
}

func (p *Processor) Release() {
	p.ProcLog.Infoln("Release processor...")

	p.SystemContext.Release()

	p.ProcLog.Infoln("Processor released")
}
