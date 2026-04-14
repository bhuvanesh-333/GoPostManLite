import axios from 'axios'

const lapiClient = axios.create({
  baseURL: 'http://localhost:8080/api',
  headers: {
    'Content-Type': 'application/json'
  }
})

export async function send(purl, pbody) {
  try {
    const pres = await lapiClient.post(purl, pbody)

    if(pres.data.status === "E") {
      return {
        status: "E",
        message: pres.data.message,
        code: pres.data.code
      }
    }

    return {
      status: "S",
      data: pres.data.data
    }
  } catch(perr) {
    return {
      status: "E",
      message: "network error",
      code: "NET01"
    }
  }
}
