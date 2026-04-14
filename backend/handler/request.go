package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gopostman/pkg/apperror"
	"gopostman/service"
)

func HandleRequest(pw http.ResponseWriter, pr *http.Request) {
	pw.Header().Set("Content-Type", "application/json")

	if pr.Method != http.MethodPost {
		lerrBody := apperror.New("REQ01", "method not allowed")
		lerrBytes, _ := json.Marshal(lerrBody)
		fmt.Fprint(pw, string(lerrBytes))
		return
	}

	var lreqPayload map[string]interface{}
	lerr := json.NewDecoder(pr.Body).Decode(&lreqPayload)
	if lerr != nil {
		lerrBody := apperror.New("REQ02", "invalid json body")
		lerrBytes, _ := json.Marshal(lerrBody)
		fmt.Fprint(pw, string(lerrBytes))
		return
	}

	lmethod, lok := lreqPayload["method"].(string)
	lurl, lok2 := lreqPayload["url"].(string)

	if !lok || !lok2 || lmethod == "" || lurl == "" {
		lerrBody := apperror.New("REQ03", "missing method or url")
		lerrBytes, _ := json.Marshal(lerrBody)
		fmt.Fprint(pw, string(lerrBytes))
		return
	}

	lheaders := make(map[string]string)
	if lhMap, lok := lreqPayload["headers"].(map[string]interface{}); lok {
		for lk, lv := range lhMap {
			lheaders[lk] = fmt.Sprintf("%v", lv)
		}
	}

	ldata, lerrResult := service.ExecuteRequest(lmethod, lurl, lheaders, lreqPayload["body"])
	if lerrResult != nil {
		if lappErr, lok := lerrResult.(*apperror.AppError); lok {
			lerrBytes, _ := json.Marshal(lappErr)
			fmt.Fprint(pw, string(lerrBytes))
		} else {
			ldefErr := apperror.New("REQ04", lerrResult.Error())
			lerrBytes, _ := json.Marshal(ldefErr)
			fmt.Fprint(pw, string(lerrBytes))
		}
		return
	}

	lres := map[string]interface{}{
		"status": "S",
		"data":   ldata,
	}

	lresBytes, lfinalErr := json.Marshal(lres)
	if lfinalErr != nil {
		return
	}

	fmt.Fprint(pw, string(lresBytes))
}
