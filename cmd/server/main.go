// Copyright (C) 2022 Check Point Software Technologies Ltd. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"os"
	"time"

	"openappsec.io/errors/errorloader"

	"openappsec.io/log"
	"openappsec.io/smartsync-shared-files/internal/app/ingector"
)

const (
	initTimeout    = 15
	stopTimeout    = 15
	exitCauseError = 1
	exitCauseDone  = 0
	errorsFilePath = "configs/error-responses.json"
	msrvErrCode    = "1111"
)

func main() {
	initCtx, initCancel := context.WithTimeout(context.Background(), initTimeout*time.Second)
	if err := errorloader.Configure(errorsFilePath, msrvErrCode); err != nil {
		log.WithContext(initCtx).Error("Failed to load error responses: ", err)
		initCancel()
		os.Exit(exitCauseError)
	}
	app, err := ingector.InitializeApp(initCtx)
	initCancel()
	if err != nil {
		log.Error("Failed to initialize service: ", err)
		os.Exit(exitCauseError)
	}

	exitCode := exitCauseDone
	if err := app.Start(); err != nil {
		log.WithContext(initCtx).Error("Failed to start app: ", err.Error())
		exitCode = exitCauseError
	}

	stopCtx, stopCancel := context.WithTimeout(context.Background(), stopTimeout*time.Second)
	if err := app.Stop(stopCtx); err != nil {
		log.WithContext(context.Background()).Error("Failed to stop app: ", err.Error())
		exitCode = exitCauseError
	}

	stopCancel()
	os.Exit(exitCode)
}
