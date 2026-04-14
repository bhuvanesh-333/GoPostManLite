<template>
  <v-container fluid class="pa-6">
    <div class="d-flex align-center mb-6">
      <v-select
        v-model="lmethod"
        :items="lmethods"
        outlined
        dense
        hide-details
        class="font-weight-bold"
        style="max-width: 130px; border-radius: 4px 0 0 4px;"
        :color="methodColor(lmethod)"
      ></v-select>
      <v-text-field
        v-model="lurl"
        placeholder="Enter request URL"
        outlined
        dense
        hide-details
        class="flex-grow-1"
        style="border-radius: 0;"
        @keyup.enter="sendRequestWrapper"
      ></v-text-field>
      <v-btn
        color="primary"
        height="40"
        class="px-6 font-weight-bold"
        style="border-radius: 0 4px 4px 0;"
        @click="sendRequestWrapper"
        :loading="lloading"
        depressed
      >
        Send
      </v-btn>
    </div>

    <!-- Error State Rule -->
    <v-alert
      v-if="lshowError"
      type="error"
      dense
      class="mb-4"
    >
      {{ lerror }} ({{ lerrorCode }})
    </v-alert>

    <!-- Request Details Tabs -->
    <v-card outlined class="mb-6">
      <v-tabs v-model="ltab" dark color="primary" background-color="#1e1e1e">
        <v-tab>Params</v-tab>
        <v-tab>Headers</v-tab>
        <v-tab :disabled="!isBodyAllowed">Body</v-tab>
      </v-tabs>

      <v-tabs-items v-model="ltab" style="background-color: transparent;">
        <!-- Params -->
        <v-tab-item>
          <v-card-text>
             <div class="text-subtitle-1 mb-2">Query Parameters</div>
             <v-text-field value="Not implemented as independent inputs yet, use URL string." disabled outlined dense></v-text-field>
          </v-card-text>
        </v-tab-item>

        <!-- Headers -->
        <v-tab-item>
          <v-data-table
             :headers="lheaderColumns"
             :items="lheadersList"
             hide-default-footer
             class="elevation-0 transparent"
             disable-pagination
          >
             <template v-slot:item.key="{ item }">
               <v-text-field v-model="item.key" dense placeholder="Key" hide-details solo flat outlined></v-text-field>
             </template>
             <template v-slot:item.value="{ item }">
               <v-text-field v-model="item.value" dense placeholder="Value" hide-details solo flat outlined></v-text-field>
             </template>
             <template v-slot:item.action="{ item }">
               <v-btn icon color="error" @click="removeHeader(lheadersList.indexOf(item))">
                 <v-icon>mdi-delete</v-icon>
               </v-btn>
             </template>
             <template v-slot:footer>
               <v-toolbar flat color="transparent">
                 <v-btn text color="primary" @click="addHeader">
                   <v-icon left>mdi-plus</v-icon> Add Row
                 </v-btn>
               </v-toolbar>
             </template>
          </v-data-table>
        </v-tab-item>

        <!-- Body -->
        <v-tab-item>
           <v-card-text class="pa-0">
             <v-textarea
               v-model="lbody"
               solo
               flat
               hide-details
               placeholder="Raw JSON Body..."
               rows="10"
               class="font-mono"
             ></v-textarea>
           </v-card-text>
        </v-tab-item>
      </v-tabs-items>
    </v-card>

    <!-- Response Section -->
    <v-card outlined v-if="lresponse">
      <v-card-title class="d-flex align-center py-2" style="background-color: #252525;">
        <span class="mr-4 text-subtitle-1 font-weight-bold">Response</span>
        <v-chip :color="responseStatusColor" small dark class="font-weight-bold mr-2">
          {{ lresponse.status }} {{ lresponse.statusText }}
        </v-chip>
        <v-chip color="grey darken-2" small dark class="font-weight-bold mr-2">
          Time: {{ lresponse.time }}
        </v-chip>
        <v-spacer></v-spacer>
        <v-btn icon small @click="copyResponse" title="Copy Body">
          <v-icon small>mdi-content-copy</v-icon>
        </v-btn>
        <v-btn icon small @click="lresponse = null" title="Clear">
          <v-icon small>mdi-close</v-icon>
        </v-btn>
      </v-card-title>
      <v-divider></v-divider>

      <v-tabs v-model="lrespTab" dark color="primary" background-color="#1e1e1e" height="36">
        <v-tab class="text-caption">Body</v-tab>
        <v-tab class="text-caption">Headers</v-tab>
      </v-tabs>

      <v-tabs-items v-model="lrespTab" style="background-color: transparent;">
        <v-tab-item>
          <v-card-text class="pa-0">
            <div class="code-viewer pa-4 overflow-y-auto" style="max-height: 400px;">
              <pre><code class="language-json">{{ prettyResponseBody }}</code></pre>
            </div>
          </v-card-text>
        </v-tab-item>
        <v-tab-item>
          <v-card-text>
            <div v-for="(val, key) in lresponse.headers" :key="key" class="mb-1 text-body-2 font-mono">
              <strong class="primary--text">{{ key }}:</strong> {{ val }}
            </div>
          </v-card-text>
        </v-tab-item>
      </v-tabs-items>
    </v-card>
  </v-container>
</template>

<script>
import { send } from '../services/api'

export default {
  name: 'ApiTester',
  data() {
    return {
      lloading: false,
      lerror: "",
      lerrorCode: "",
      lshowError: false,
      lresponse: null,

      lmethod: 'GET',
      lmethods: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'],
      lurl: 'https://jsonplaceholder.typicode.com/todos/1',
      ltab: 0,
      lrespTab: 0,
      lheadersList: [
        { key: 'Accept', value: 'application/json' }
      ],
      lheaderColumns: [
        { text: 'Key', value: 'key', sortable: false, width: '45%' },
        { text: 'Value', value: 'value', sortable: false, width: '45%' },
        { text: '', value: 'action', sortable: false, width: '10%', align: 'end' }
      ],
      lbody: '',
    }
  },
  computed: {
    isBodyAllowed() {
      return ['POST', 'PUT', 'PATCH', 'DELETE'].includes(this.lmethod);
    },
    prettyResponseBody() {
      if (!this.lresponse || !this.lresponse.body) return '';
      if (typeof this.lresponse.body === 'object') {
        return JSON.stringify(this.lresponse.body, null, 2);
      }
      return this.lresponse.body;
    },
    responseStatusColor() {
      if (!this.lresponse) return 'grey';
      const lcode = this.lresponse.status;
      if (lcode >= 200 && lcode < 300) return 'success';
      if (lcode >= 300 && lcode < 400) return 'info';
      if (lcode >= 400 && lcode < 500) return 'warning';
      return 'error';
    }
  },
  watch: {
    lmethod() {
      if (!this.isBodyAllowed && this.ltab === 2) {
        this.ltab = 0; 
      }
    }
  },
  created() {
    if (this.$route.params.restoreReq) {
      const lreq = this.$route.params.restoreReq;
      this.lmethod = lreq.method;
      this.lurl = lreq.url;
      this.lheadersList = Object.keys(lreq.headers || {}).map(k => ({ key: k, value: lreq.headers[k] }));
      this.lbody = lreq.body || '';
    }
  },
  methods: {
    methodColor(pm) {
      const lcolors = {
        GET: 'green',
        POST: 'orange',
        PUT: 'blue',
        PATCH: 'purple',
        DELETE: 'red'
      };
      return lcolors[pm] || 'primary';
    },
    addHeader() {
      this.lheadersList.push({ key: '', value: '' });
    },
    removeHeader(pindex) {
      this.lheadersList.splice(pindex, 1);
    },
    async sendRequestWrapper() {
      if (!this.lurl) {
        this.lerror = "url required";
        this.lerrorCode = "VAL01";
        this.lshowError = true;
        return;
      }
      
      this.lshowError = false;
      this.lerror = "";
      this.lresponse = null;
      this.lloading = true;

      const lheadersMap = {};
      this.lheadersList.forEach(lh => {
        if (lh.key.trim() !== '') {
          lheadersMap[lh.key.trim()] = lh.value;
        }
      });

      let lparsedBody = null;
      if (this.isBodyAllowed && this.lbody.trim() !== '') {
        try {
          lparsedBody = JSON.parse(this.lbody);
        } catch(pe) {
          lparsedBody = this.lbody;
        }
      }

      const lpayload = {
        method: this.lmethod,
        url: this.lurl,
        headers: lheadersMap,
        body: lparsedBody
      };

      try {
        const pres = await send('/request', lpayload);

        if(pres.status === "E") {
          this.lerror = pres.message;
          this.lerrorCode = pres.code;
          this.lshowError = true;
          return;
        }

        if(pres.status === "S") {
          this.lresponse = pres.data;
          this.saveHistory(lpayload, pres.data.status);
        }

      } catch (perr) {
        this.lerror = "network error";
        this.lerrorCode = "NET01";
        this.lshowError = true;
      } finally {
        this.lloading = false;
        this.lrespTab = 0;
      }
    },
    saveHistory(preqPayload, pstatus) {
      const lhistoryItem = {
        id: Date.now(),
        time: new Date().toLocaleString(),
        method: preqPayload.method,
        url: preqPayload.url,
        status: pstatus,
        headers: preqPayload.headers,
        body: typeof preqPayload.body === 'object' ? JSON.stringify(preqPayload.body) : preqPayload.body
      };
      
      let lhistory = JSON.parse(localStorage.getItem('gopostman_history') || '[]');
      lhistory.unshift(lhistoryItem);
      if (lhistory.length > 50) lhistory.pop();
      localStorage.setItem('gopostman_history', JSON.stringify(lhistory));
    },
    copyResponse() {
      navigator.clipboard.writeText(this.prettyResponseBody);
    }
  }
}
</script>

<style scoped>
.font-mono {
  font-family: 'Consolas', 'Courier New', monospace;
}
.code-viewer {
  background-color: #1e1e1e;
  border-radius: 4px;
}
.code-viewer pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
}
.code-viewer code {
  color: #a6e22e;
  background: transparent;
  box-shadow: none;
}
</style>
