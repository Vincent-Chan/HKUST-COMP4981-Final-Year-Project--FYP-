package client

// import (
// 	"bytes"
// 	"encoding/json"
// 	"net/url"
// 	"os/exec"
// 	"strconv"
// 	"sync"
// 	"testing"
// 	"time"
// )

// func sendGraderPost(t *testing.T) *string {
// 	requestData := map[string]interface{}{
// 		"code": "print(\"hello \" + input())",
// 	}
// 	payload, err := json.Marshal(requestData)
// 	if err != nil {
// 		t.Errorf("error marshaling JSON: %v", err)
// 		return nil
// 	}

// 	baseURL := "http://localhost:3080/v1/student/courses/2/exercises/46/test"
// 	params := url.Values{}
// 	params.Add("semester", "2430")
// 	fullURL := baseURL + "?" + params.Encode()

// 	cmd := exec.Command("curl", "-s", "-X", "POST",
// 		"-H", "Cookie: user_id=1",
// 		"-H", "Content-Type: application/json",
// 		"-d", string(payload),
// 		fullURL)

// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		t.Error("error in executing curl command:", err)
// 		return nil
// 	}
// 	outputStr := string(output)
// 	return &outputStr
// }

// func sendGraderGet(t *testing.T, taskId string) (int, *string) {
// 	baseURL := "http://localhost:3080/v1/student/courses/2/exercises/46/grade_result"
// 	params := url.Values{}
// 	params.Add("semester", "2430")
// 	params.Add("task_id", taskId)
// 	fullURL := baseURL + "?" + params.Encode()

// 	cmd := exec.Command("curl", "-s", "-w", "%{http_code}\n", "-X", "GET",
// 		"-H", "Cookie: user_id=1",
// 		fullURL)

// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		t.Error("error in executing curl command:", err)
// 		return 0, nil
// 	}
// 	// extract status code
// 	lines := bytes.Split(output, []byte("\n"))
// 	if len(lines) < 2 {
// 		t.Error("unexpected output format from curl")
// 		return 0, nil
// 	}

// 	statusCodeStr := string(lines[len(lines)-2])
// 	statusCode, err := strconv.Atoi(statusCodeStr)
// 	if err != nil {
// 		t.Error("error converting status code to integer:", err)
// 		return 0, nil
// 	}

// 	// extract response body
// 	responseBody := bytes.Join(lines[:len(lines)-2], []byte("\n"))
// 	responseBodyStr := string(responseBody)
// 	return statusCode, &responseBodyStr
// }

// func TestGraderFlood(t *testing.T) {
// 	t.Log("Start to flood the grader")
// 	t.Log("Submit 15 tasks to the grader")
// 	wg := sync.WaitGroup{}
// 	wg.Add(15)
// 	for i := 0; i < 15; i++ {
// 		go func(i int) {
// 			defer wg.Done()
// 			output := sendGraderPost(t)
// 			// t.Logf("curl post output: %s", *output)

// 			// unmarshal output
// 			var responseData map[string]interface{}
// 			err := json.Unmarshal([]byte(*output), &responseData)
// 			if err != nil {
// 				t.Errorf("error unmarshaling JSON response: %v", err)
// 				return
// 			}
// 			taskID, exists := responseData["task_id"]
// 			if exists {
// 				t.Logf("Extracted task_id: %v", taskID)
// 			} else {
// 				t.Error("task_id not found in the response.")
// 			}
// 			// mimic polling by frontend
// 			for {
// 				statusCode, _ := sendGraderGet(t, taskID.(string))
// 				// t.Logf("curl get output: %s", *outputGet)
// 				time.Sleep(10 * time.Second)
// 				if statusCode != 204 {
// 					if statusCode == 200 {
// 						t.Logf("output received: %d", i)
// 					} else {
// 						t.Errorf("output lost: %d", i)
// 					}
// 					break
// 				}
// 			}
// 		}(i)
// 	}
// 	t.Log("Start waiting")
// 	wg.Wait()
// 	t.Log("Finish flooding")
// }
