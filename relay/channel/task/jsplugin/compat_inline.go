package jsplugin

import (
	"net/http"

	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
)

// The inline task pipeline addresses adaptors through the map-based contract
// that the shipped video adaptors use. These wrappers keep plugin tasks
// buildable without changing the host's polling code.

func (a *TaskAdaptor) DoResponse(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (string, []byte, *dto.TaskError) {
	submitted, taskErr := a.ParseResponse(c, resp, info)
	if taskErr != nil {
		return "", nil, taskErr
	}
	if submitted == nil {
		return "", nil, nil
	}
	return submitted.UpstreamTaskID, submitted.TaskData, nil
}

func (a *TaskAdaptor) FetchTask(baseURL, key string, body map[string]any, proxy string) (*http.Response, error) {
	task := &model.Task{}
	if id, ok := body["task_id"].(string); ok {
		task.TaskID = id
	}
	return a.fetchTaskWithTask(baseURL, key, task, proxy)
}

func (a *TaskAdaptor) ParseTaskResult(respBody []byte) (*relaycommon.TaskInfo, error) {
	return a.parseTaskResultForTask(&model.Task{}, nil, respBody)
}

var _ channel.TaskAdaptor = (*TaskAdaptor)(nil)
