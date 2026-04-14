package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"gopostman/pkg/apperror"
)

func ExecuteRequest(pmethod string, purl string, pheaders map[string]string, pbodyData interface{}) (interface{}, error) {
	lstart := time.Now()

	var lreqBody io.Reader
	if pbodyData != nil {
		if lstr, lok := pbodyData.(string); lok && lstr != "" {
			lreqBody = bytes.NewBuffer([]byte(lstr))
		} else {
			lb, lerr := json.Marshal(pbodyData)
			if lerr == nil {
				lreqBody = bytes.NewBuffer(lb)
			}
		}
	}

	lreq, lerr := http.NewRequest(pmethod, purl, lreqBody)
	if lerr != nil {
		return nil, apperror.New("SRV01", "failed to create request: "+lerr.Error())
	}

	for lk, lv := range pheaders {
		lreq.Header.Set(lk, lv)
	}

	lclient := &http.Client{
		Timeout: 30 * time.Second,
	}
	lresp, lerr := lclient.Do(lreq)
	
	lelapsed := time.Since(lstart)
	ltimeStr := fmt.Sprintf("%dms", lelapsed.Milliseconds())

	if lerr != nil {
		return nil, apperror.New("SRV02", "request failed: "+lerr.Error())
	}
	defer lresp.Body.Close()

	lrespHeaders := make(map[string]string)
	for lk, lv := range lresp.Header {
		if len(lv) > 0 {
			lrespHeaders[lk] = lv[0]
		}
	}

	lrespBodyBytes, _ := io.ReadAll(lresp.Body)

	var lrespBodyData interface{}
	if len(lrespBodyBytes) > 0 {
		if lerr := json.Unmarshal(lrespBodyBytes, &lrespBodyData); lerr != nil {
			lrespBodyData = string(lrespBodyBytes)
		}
	}

	lresult := map[string]interface{}{
		"status":     lresp.StatusCode,
		"statusText": lresp.Status,
		"headers":    lrespHeaders,
		"body":       lrespBodyData,
		"time":       ltimeStr,
	}

	return lresult, nil
}
