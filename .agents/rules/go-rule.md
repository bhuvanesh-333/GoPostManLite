---
trigger: always_on
---

GO LANG GLOBAL CODING RULES

These rules must be followed for all generated Golang code.

ERROR HANDLING RULES

1. Every function must return error
   All child functions must return error to parent

Example:
func GetUser() (User, error)
func CreateUser() error
func BuildRequest() (*http.Request, error)

Never swallow errors.

Always propagate upward.

2. API response format

Success:
{
"status":"S",
"data":{}
}

Error:
{
"status":"E",
"code":"AAA01",
"message":"error message"
}

3. Error Code Format

AAA01

AAA = package first 3 letters
01 = increment number

Examples

REQ01
REQ02
DBX01
AUT01

4. Central Error Package

Create pkg/apperror

type AppError struct {
Status string `json:"status"`
Code string `json:"code"`
Message string `json:"message"`
}

func New(pcode string, pmsg string) *AppError {
return &AppError{
Status:"E",
Code:pcode,
Message:pmsg,
}
}

5. Error propagation

Repository → Service → Handler

Always return error upward.

Never handle silently.

VARIABLE NAMING RULES

6. Parameter variables must prefix with p

Example:

func CreateUser(pname string, page int)

func SendRequest(purl string)

func BuildHeader(pheaders map[string]string)

7. Local variables must prefix with l

Example:

lname := pname
lcount := page
lreq := http.NewRequest(...)
lbody := []byte{}

8. Struct variables

luser := User{}
lresponse := Response{}

9. Error variables

lerr := error

Always use:

lerr

Never use:

err

RESPONSE WRITING RULES

10. Must use json.Marshal

lresBytes, lerr := json.Marshal(lresponse)
if lerr != nil {
return lerr
}

11. Must use fmt.Fprint

fmt.Fprint(pw, string(lresBytes))

12. Never use json.NewEncoder

Wrong:

json.NewEncoder(w).Encode(res)

This is not allowed.

13. Handler Response Example

func Send(pw http.ResponseWriter, pr *http.Request) {

ldata, lerr := service.Send()

if lerr != nil {

lerrBytes, _ := json.Marshal(lerr)
fmt.Fprint(pw, string(lerrBytes))
return

}

lres := map[string]interface{}{
"status":"S",
"data":ldata,
}

lresBytes, lerr := json.Marshal(lres)
if lerr != nil {
return
}

fmt.Fprint(pw, string(lresBytes))
}

FUNCTION RULES

14. No inline error handling

Wrong:

if err != nil {
fmt.Println(err)
}

Correct:

return apperror.New("REQ01","invalid request")

15. All layers must return error

Repository
Service
Handler

All must return error.

STRUCTURE RULES

16. File structure

pkg/apperror/error.go

api/handler.go

service/request.go

repo/request.go

17. API handler must only send response

Handler must not contain business logic.

Service contains logic.

Repository contains DB.

FRONTEND RULE

18. frontend checks status

if(response.status === "E"){
show error
}

if(response.status === "S"){
show data
}

GLOBAL RULE

19. No panic

panic not allowed

20. No log.Fatal

not allowed

21. All responses must be JSON

22. All errors must use AppError struct
