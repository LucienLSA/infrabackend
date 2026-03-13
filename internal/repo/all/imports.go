package all

import (
	_ "aidoc-backend/internal/repo/auth"
	_ "aidoc-backend/internal/repo/connection"
	_ "aidoc-backend/internal/repo/cpu"
	_ "aidoc-backend/internal/repo/envcheck"
	_ "aidoc-backend/internal/repo/notify"
	_ "aidoc-backend/internal/repo/schedulerlogs"
	_ "aidoc-backend/internal/repo/serverlist"
	_ "aidoc-backend/internal/repo/software/softwarerepo"
	_ "aidoc-backend/internal/repo/storage"
	_ "aidoc-backend/internal/repo/tasks"
)
