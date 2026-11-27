package imports

import (
	_ "github.com/lowe21/lxv/core"

	_ "saas-dd-business/internal/controller"
	_ "saas-dd-business/internal/sdk"
	_ "saas-dd-business/internal/service/logic"
	_ "saas-dd-business/internal/worker/queue"
	_ "saas-dd-business/internal/worker/task"
)
