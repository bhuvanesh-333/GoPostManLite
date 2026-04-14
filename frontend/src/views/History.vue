<template>
  <v-container class="pa-6">
    <div class="d-flex align-center justify-space-between mb-4">
      <h2 class="text-h5 font-weight-bold">Request History</h2>
      <v-btn color="error" outlined small @click="clearHistory">Clear History</v-btn>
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

    <v-card v-if="lhistory.length === 0" outlined class="pa-4 text-center grey--text">
      No history found. Try sending some requests!
    </v-card>

    <v-list v-else two-line class="transparent pa-0">
      <v-card v-for="item in lhistory" :key="item.id" outlined class="mb-3">
        <v-list-item @click="loadRequest(item)">
          <v-list-item-avatar>
            <v-chip :color="methodColor(item.method)" small dark class="font-weight-bold">
              {{ item.method }}
            </v-chip>
          </v-list-item-avatar>
          <v-list-item-content>
            <v-list-item-title class="font-weight-medium">{{ item.url }}</v-list-item-title>
            <v-list-item-subtitle class="text-caption grey--text">
              <v-chip x-small :color="statusColor(item.status)" class="mr-2 white--text px-1">{{ item.status }}</v-chip>
              {{ item.time }}
            </v-list-item-subtitle>
          </v-list-item-content>
          <v-list-item-action>
            <v-btn icon @click.stop="deleteItem(item.id)">
              <v-icon color="grey">mdi-delete</v-icon>
            </v-btn>
          </v-list-item-action>
        </v-list-item>
      </v-card>
    </v-list>
  </v-container>
</template>

<script>
export default {
  name: 'History',
  data() {
    return {
      lloading: false,
      lerror: "",
      lerrorCode: "",
      lshowError: false,
      lresponse: null,
      lhistory: []
    }
  },
  mounted() {
    this.lhistory = JSON.parse(localStorage.getItem('gopostman_history') || '[]');
  },
  methods: {
    methodColor(pm) {
      const lcolors = { GET: 'green', POST: 'orange', PUT: 'blue', PATCH: 'purple', DELETE: 'red' };
      return lcolors[pm] || 'primary';
    },
    statusColor(pcode) {
      if (pcode >= 200 && pcode < 300) return 'success';
      if (pcode >= 400) return 'error';
      return 'info';
    },
    clearHistory() {
      if(confirm("Are you sure you want to clear all history?")) {
        localStorage.removeItem('gopostman_history');
        this.lhistory = [];
      }
    },
    deleteItem(pid) {
      this.lhistory = this.lhistory.filter(h => h.id !== pid);
      localStorage.setItem('gopostman_history', JSON.stringify(this.lhistory));
    },
    loadRequest(pitem) {
      this.$router.push({ name: 'ApiTester', params: { restoreReq: pitem } });
    }
  }
}
</script>
