---
trigger: always_on
---

VUE2 VUETIFY2 FRONTEND STRICT RULES

All API responses follow:

Success:
{
status:"S",
data:{}
}

Error:
{
status:"E",
code:"AAA01",
message:"error"
}

FRONTEND MUST HANDLE BOTH.

---

1. API CALL RULE

All API calls must use axios.

Always wrap in try catch.

Example:

async sendRequest() {

this.lloading = true

try {

const pres = await this.$axios.post("/api/request", pbody)

if(pres.data.status === "E"){

this.lerror = pres.data.message
this.lerrorCode = pres.data.code
this.lshowError = true
return

}

this.lresponse = pres.data.data

} catch(perr){

this.lerror = "network error"
this.lshowError = true

} finally {
this.lloading = false
}

}

---

2. VARIABLE NAMING RULE

Props / parameters → prefix p

Example:

sendRequest(purl)

Local variables → prefix l

Example:

ldata
lresponse
lerror
lloading
lheaders

---

3. ERROR STATE RULE

Every page must have:

data() {
return {

lloading:false,
lerror:"",
lerrorCode:"",
lshowError:false,
lresponse:null

}
}

---

4. ERROR DISPLAY RULE

Use Vuetify alert

<v-alert
v-if="lshowError"
type="error"
dense

>

{{ lerror }} ({{ lerrorCode }}) </v-alert>

---

5. SUCCESS RULE

Only read data when status S

Wrong:

this.lresponse = pres.data

Correct:

if(pres.data.status === "S"){
this.lresponse = pres.data.data
}

---

6. LOADING RULE

Use loading for button

<v-btn :loading="lloading">
Send
</v-btn>

---

7. GLOBAL API HELPER

Create services/api.js

export async function send(purl, pbody){

try{

const pres = await axios.post(purl, pbody)

if(pres.data.status === "E"){
return {
status:"E",
message:pres.data.message,
code:pres.data.code
}
}

return {
status:"S",
data:pres.data.data
}

}catch(perr){

return {
status:"E",
message:"network error",
code:"NET01"
}

}

}

---

8. COMPONENT RULE

Components must not call axios directly.

Always use api helper.

---

9. RESPONSE VIEW RULE

Only show response when success

<div v-if="lresponse">
{{ lresponse }}
</div>

---

10. ERROR FIRST RULE

Always check error first

if(res.status === "E"){
show error
return
}

---

11. NO CONSOLE.LOG RULE

No console.log in production

---

12. ALL API CALLS MUST HANDLE

network error
backend error
empty response
timeout

---

13. FORM VALIDATION RULE

Before send:

if(!this.lurl){
this.lerror = "url required"
this.lshowError = true
return
}

---

14. CLEAR ERROR RULE

Before new request

this.lshowError = false
this.lerror = ""

---

15. STATUS CHECK RULE

Frontend must only rely on:

status S
status E

not HTTP status code.

---

END RULE
