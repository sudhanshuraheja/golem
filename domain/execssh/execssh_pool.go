package execssh

import (
	"os"
	"os/signal"
	"time"

	"github.com/sudhanshuraheja/golem/domain/artifacts"
	"github.com/sudhanshuraheja/golem/domain/commands"
	"github.com/sudhanshuraheja/golem/domain/servers"
	"github.com/sudhanshuraheja/golem/pkg/localutils"
	"github.com/sudhanshuraheja/golem/pkg/logger"
)

type SSHPool struct {
	log *logger.CLILogger
}

func NewSSHPool(log *logger.CLILogger) *SSHPool {
	return &SSHPool{
		log: log,
	}
}

func (s *SSHPool) Start(srvs servers.Servers, cmds *[]commands.Command, artfs []*artifacts.Artifact, procs int) {
	startTime := time.Now()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	defer signal.Stop(quit)

	runParallel(srvs, procs, func(srv servers.Server) {
		s.execRecipeOnServer(srv, cmds, artfs)
	}, quit)

	s.log.Announce("").Msgf("completed %s", localutils.TimeInSecs(startTime))
}

func (s *SSHPool) execRecipeOnServer(srv servers.Server, cmds *[]commands.Command, artfs []*artifacts.Artifact) {
	shell := SSH{log: s.log}
	err := shell.Connect(&srv)
	if err != nil {
		s.log.Error(srv.Name).Msgf("%v, please try", err)
		s.log.Success(srv.Name).Msgf("$ ssh-keyscan -p %d %s >> ~/.ssh/known_hosts", srv.Port, localutils.StringPtrValue(srv.PublicIP, ""))
		return
	}

	if artfs != nil {
		shell.Upload(artfs)
	}
	if cmds != nil {
		shell.Run(*cmds)
	}
	shell.Close()
}
