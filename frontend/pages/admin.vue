<script setup lang="ts">
const { public: { apiBase } } = useRuntimeConfig()
const user = ref('nafis'), key = ref(''), authed = ref(false), error = ref(''), loading = ref(false), s = ref<any>(null)
let timer: any
const tab = ref<'ringkasan' | 'data' | 'pls'>('ringkasan'), page = ref(1), PER = 15
const pct = computed(() => s.value ? Math.min(100, Math.round(s.value.total / s.value.target * 100)) : 0)
const max = (a: any[]) => Math.max(1, ...a.map(x => x.value))
const headers = () => ({ 'X-Admin-Key': key.value, 'X-Admin-User': user.value })
const R = 54, C = 2 * Math.PI * R

const NAMA: Record<string, string> = { SQ: 'Kualitas Sistem', IQ: 'Kualitas Informasi', PA: 'Akses Dirasakan', PE: 'Efektivitas Dirasakan', EE: 'Kemudahan Penggunaan', US: 'Kepuasan Pengguna', CI: 'Niat Lanjut Pakai', AU: 'Penggunaan Aktual', SB: 'Manfaat Bersih' }
const WARNA = ['#14b8a6', '#6366f1', '#f59e0b', '#ec4899', '#22c55e', '#0ea5e9', '#a855f7', '#f97316', '#84cc16']
const all = ref<any[]>([]), items = ref<any[]>([]), q = ref(''), edit = ref<any>(null), saving = ref(false), msg = ref('')
const opt: Record<string, string[]> = {
  jenis_kelamin: ['Laki-laki', 'Perempuan'], jenjang: ['Sarjana (S1)', 'Magister (S2)', 'Doktor (S3)'],
  frekuensi: ['Setiap hari', '2-3 kali per minggu', 'Sekali per minggu', 'Sesekali'], lama_pakai: ['Lebih dari 2 tahun', '1-2 tahun', 'Kurang dari 1 tahun']
}
const LABEL: Record<string, string> = { jenis_kelamin: 'Jenis kelamin', jenjang: 'Jenjang', frekuensi: 'Frekuensi', lama_pakai: 'Lama pakai' }
const avg = (r: any) => { const v = Object.values(r.answers) as number[]; return v.length ? v.reduce((a, b) => a + b, 0) / v.length : 0 }
const tone = (v: number) => v >= 5.5 ? 'hi' : v >= 4.5 ? 'mid' : 'lo'
const ini = (n: string) => n.split(' ').filter(Boolean).slice(0, 2).map(w => w[0]).join('').toUpperCase()
const hue = (n: string) => (n.charCodeAt(0) * 37 + n.length * 11) % 360
const shown = computed(() => { const k = q.value.toLowerCase().trim(); return k ? all.value.filter(r => [r.nama, r.nim, r.jurusan, r.fakultas].join(' ').toLowerCase().includes(k)) : all.value })
const pages = computed(() => Math.max(1, Math.ceil(shown.value.length / PER)))
const rows = computed(() => shown.value.slice((page.value - 1) * PER, page.value * PER))
const BLN = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']
const perBulan = computed(() => {
  const m: Record<string, number> = {}
  for (const x of s.value?.per_hari || []) m[x.label.slice(0, 7)] = (m[x.label.slice(0, 7)] || 0) + x.value
  return Object.keys(m).sort().map(k => ({ label: BLN[+k.slice(5) - 1], value: m[k] }))
})
watch(q, () => { page.value = 1 })

const pls = ref<any>(null), plsBusy = ref(false), plsErr = ref(''), boot = ref(5000)
async function runPls() {
  plsBusy.value = true; plsErr.value = ''
  try { pls.value = await $fetch('/api/admin/pls', { baseURL: apiBase, headers: headers(), query: { boot: boot.value } }) }
  catch (e: any) { plsErr.value = e?.data?.error || 'Perhitungan gagal.' } finally { plsBusy.value = false }
}
const f2lbl = (v: number) => v >= 0.35 ? 'besar' : v >= 0.15 ? 'sedang' : v >= 0.02 ? 'kecil' : 'tidak ada'
const r2lbl = (v: number) => v >= 0.75 ? 'kuat' : v >= 0.5 ? 'moderat' : v > 0 ? 'lemah' : ''
const effRows = computed(() => {
  const out: any[] = []
  for (const e of pls.value?.effects || []) {
    const rows = [['Langsung', e.Direct], ['Tidak langsung', e.Indirect], ['Total', e.Total]].filter(x => (x[1] as any).Orig !== 0 || x[0] === 'Total')
    rows.forEach((x, i) => out.push({ key: e.From + e.To + x[0], from: e.From, to: e.To, jenis: x[0], s: x[1], span: i === 0 ? rows.length : 0 }))
  }
  return out
})
const pv = (p: number) => p < 0.001 ? '< 0.001' : p.toFixed(3)
async function load() {
  loading.value = true
  try {
    s.value = await $fetch('/api/admin/stats', { baseURL: apiBase, headers: headers() })
    authed.value = true; error.value = ''; if (!edit.value) loadAll().catch(() => {})
    sessionStorage.setItem('adminKey', key.value); sessionStorage.setItem('adminUser', user.value)
  } catch (e: any) {
    authed.value = false; clearInterval(timer)
    error.value = e?.status === 401 ? 'Username atau password salah.' : 'Tidak dapat menghubungi API.'
  } finally { loading.value = false }
}
async function loadAll() {
  all.value = await $fetch<any[]>('/api/admin/respondents', { baseURL: apiBase, headers: headers() })
  if (!items.value.length) items.value = await $fetch<any[]>('/api/items', { baseURL: apiBase })
}
function open(r: any) { edit.value = JSON.parse(JSON.stringify(r)); msg.value = '' }
async function save() {
  saving.value = true; msg.value = ''
  try {
    await $fetch('/api/admin/respondents/' + edit.value.id, { baseURL: apiBase, method: 'PUT', headers: headers(), body: edit.value })
    edit.value = null; await Promise.all([loadAll(), load()])
  } catch (e: any) { msg.value = e?.data?.error || 'Gagal menyimpan.' } finally { saving.value = false }
}
async function remove() {
  if (!confirm('Hapus responden ' + edit.value.nama + ' beserta jawabannya?')) return
  await $fetch('/api/admin/respondents/' + edit.value.id, { baseURL: apiBase, method: 'DELETE', headers: headers() })
  edit.value = null; await Promise.all([loadAll(), load()])
}
async function login() { await load(); if (authed.value) timer = setInterval(load, 30000) }
async function download() {
  const blob = await $fetch<Blob>('/api/admin/export', { baseURL: apiBase, headers: headers() })
  const a = document.createElement('a'); a.href = URL.createObjectURL(blob); a.download = 'kuesioner.csv'; a.click()
}
function logout() { sessionStorage.removeItem('adminKey'); clearInterval(timer); authed.value = false; key.value = ''; s.value = null }
onMounted(() => { try { key.value = sessionStorage.getItem('adminKey') || ''; user.value = sessionStorage.getItem('adminUser') || user.value } catch {} ; if (key.value) login() })
onBeforeUnmount(() => clearInterval(timer))
useHead({ title: 'Dashboard Admin' })
</script>

<template>
  <div class="a-root">
    <!-- LOGIN -->
    <div v-if="!authed" class="a-loginwrap">
      <form class="a-login" @submit.prevent="login">
        <div class="a-logo">D</div>
        <h1>Selamat datang</h1>
        <p>Masuk untuk melihat perkembangan kuesioner Digilib UNDIP.</p>
        <label>Username<input v-model="user" autocomplete="username" /></label>
        <label>Password<input v-model="key" type="password" autocomplete="current-password" autofocus /></label>
        <button class="a-btn a-primary" :disabled="loading || !key">{{ loading ? 'Memeriksa...' : 'Masuk' }}</button>
        <p v-if="error" class="a-err">{{ error }}</p>
      </form>
    </div>

    <template v-else-if="s">
      <!-- HERO -->
      <header class="a-hero">
        <div class="a-wrap">
          <div class="a-nav">
            <div class="a-brand"><span class="a-logo sm">D</span> Dashboard Kuesioner</div>
            <div class="a-act">
              <button class="a-btn ghost" @click="download">⬇ Unduh CSV</button>
              <button class="a-btn ghost" @click="logout">Keluar</button>
            </div>
          </div>
          <h1>Perkembangan <em>pengisian</em></h1>
          <p>Pantau siapa saja yang sudah mengisi, kapan, dan bagaimana sebarannya. Diperbarui otomatis tiap 30 detik.</p>
          <nav class="a-tabs">
            <button :class="{ on: tab === 'ringkasan' }" @click="tab = 'ringkasan'">📊 Ringkasan</button>
            <button :class="{ on: tab === 'data' }" @click="tab = 'data'">👥 Data Responden</button>
            <button :class="{ on: tab === 'pls' }" @click="tab = 'pls'; if (!pls) runPls()">🧮 SmartPLS</button>
          </nav>
        </div>
      </header>

      <main class="a-wrap a-main">
        <!-- ===== RINGKASAN ===== -->
        <template v-if="tab === 'ringkasan'">
          <section class="a-kpis">
            <div class="a-kpi">
              <svg viewBox="0 0 130 130" class="a-donut">
                <circle cx="65" cy="65" :r="R" class="trk" />
                <circle cx="65" cy="65" :r="R" class="val" :stroke-dasharray="C" :stroke-dashoffset="C * (1 - pct / 100)" />
                <text x="65" y="72" text-anchor="middle">{{ pct }}%</text>
              </svg>
              <div><small>Pencapaian target</small><b>{{ s.total }} <span>/ {{ s.target }}</span></b><em>{{ Math.max(0, s.target - s.total) }} responden lagi</em></div>
            </div>
            <div class="a-kpi tile t1"><span class="ico">👤</span><small>Responden masuk</small><b>{{ s.total }}</b></div>
            <div class="a-kpi tile t2"><span class="ico">🎯</span><small>Target</small><b>{{ s.target }}</b></div>
            <div class="a-kpi tile t3"><span class="ico">🕒</span><small>Pengisian terakhir</small><b class="sm">{{ s.terakhir || '-' }}</b></div>
          </section>

          <section class="a-card">
            <div class="a-card-h"><h3>Waktu pengisian</h3><span>April – Oktober 2026</span></div>
            <div class="a-cols">
              <div v-for="x in perBulan" :key="x.label" class="a-col">
                <b>{{ x.value }}</b>
                <div class="a-col-bar"><i :style="{ height: (x.value / max(perBulan) * 100) + '%' }"></i></div>
                <span>{{ x.label }}</span>
              </div>
            </div>
            <div class="a-days-t">Per hari <small>(arahkan kursor ke batang)</small></div>
            <div class="a-days"><i v-for="x in s.per_hari" :key="x.label" :title="x.label + ': ' + x.value + ' orang'" :style="{ height: (x.value / max(s.per_hari) * 100) + '%' }"></i></div>
            <div class="a-days-ax"><span>{{ s.per_hari[0]?.label }}</span><span>{{ s.per_hari[s.per_hari.length - 1]?.label }}</span></div>
          </section>

          <div class="a-two">
            <section class="a-card">
              <div class="a-card-h"><h3>Per fakultas</h3><span>{{ s.per_fakultas.length }} fakultas</span></div>
              <div v-for="(x, i) in s.per_fakultas" :key="x.label" class="a-line">
                <span class="a-lbl" :title="x.label">{{ x.label }}</span>
                <div class="a-bar"><i :style="{ width: (x.value / max(s.per_fakultas) * 100) + '%', background: WARNA[i % WARNA.length] }"></i></div>
                <b>{{ x.value }}</b>
              </div>
            </section>
            <div class="a-stack">
              <section class="a-card">
                <div class="a-card-h"><h3>Per angkatan</h3></div>
                <div class="a-line" v-for="x in s.per_angkatan" :key="x.label">
                  <span class="a-lbl">{{ x.label }}</span>
                  <div class="a-bar"><i :style="{ width: (x.value / max(s.per_angkatan) * 100) + '%', background: '#6366f1' }"></i></div>
                  <b>{{ x.value }}</b>
                </div>
              </section>
              <section class="a-card">
                <div class="a-card-h"><h3>Per jenjang</h3></div>
                <div class="a-line" v-for="x in s.per_jenjang" :key="x.label">
                  <span class="a-lbl">{{ x.label }}</span>
                  <div class="a-bar"><i :style="{ width: (x.value / max(s.per_jenjang) * 100) + '%', background: '#f59e0b' }"></i></div>
                  <b>{{ x.value }}</b>
                </div>
              </section>
            </div>
          </div>

          <section class="a-card">
            <div class="a-card-h"><h3>Rata-rata jawaban per variabel</h3><span>skala 1 – 7</span></div>
            <div class="a-vars">
              <div v-for="(x, i) in s.rata_konstruk" :key="x.label" class="a-var" :style="{ '--c': WARNA[i % WARNA.length] }">
                <div class="a-var-top"><b>{{ x.value }}</b><em>{{ x.label }}</em></div>
                <div class="a-bar"><i :style="{ width: (x.value / 7 * 100) + '%' }"></i></div>
                <span>{{ NAMA[x.label] }}</span>
              </div>
            </div>
          </section>

          <section class="a-card">
            <div class="a-card-h"><h3>Pengisi terbaru</h3></div>
            <div class="a-people">
              <div v-for="r in s.terbaru.slice(0, 8)" :key="r.nim" class="a-person">
                <span class="a-av" :style="{ background: `hsl(${hue(r.nama)} 65% 45%)` }">{{ ini(r.nama) }}</span>
                <div><b>{{ r.nama }}</b><small>{{ r.jurusan }} · {{ r.waktu }}</small></div>
              </div>
            </div>
          </section>
        </template>

        <!-- ===== SMARTPLS ===== -->
        <template v-else-if="tab === 'pls'">
          <div class="a-tool">
            <div><h2>Perhitungan PLS-SEM</h2><p>Dihitung langsung dari data di database · model sama dengan file SmartPLS Anda</p></div>
            <div class="a-plsbar">
              <select v-model.number="boot" class="a-search" style="width:auto"><option :value="1000">1000 sampel bootstrap</option><option :value="5000">5000 sampel bootstrap</option><option :value="10000">10000 sampel bootstrap</option></select>
              <button class="a-btn a-primary" :disabled="plsBusy" @click="runPls">{{ plsBusy ? 'Menghitung...' : '🔄 Hitung ulang' }}</button>
            </div>
          </div>
          <p v-if="plsErr" class="a-card a-err">{{ plsErr }}</p>
          <section v-if="!pls && plsBusy" class="a-card">Menghitung, mohon tunggu...</section>
          <template v-if="pls">
            <section class="a-card a-note">
              <b>{{ pls.n }}</b> responden dengan jawaban lengkap dipakai · algoritma PLS (path weighting, mode A reflektif, stop 10⁻⁷) · bootstrap <b>{{ pls.boot }}</b> sampel.
              Responden tanpa jawaban lengkap otomatis tidak ikut dihitung.
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>1. Koefisien jalur &amp; uji hipotesis</h3><span>signifikan jika p &lt; 0.05 atau |t| &gt; 1.96</span></div>
              <div class="a-scroll"><table class="a-table">
                <thead><tr><th>Jalur</th><th>Koefisien (β)</th><th>Rata-rata boot</th><th>Std. dev</th><th>t-statistik</th><th>p-value</th><th>CI 95%</th><th>f²</th><th>VIF</th><th>Hasil</th></tr></thead>
                <tbody><tr v-for="p in pls.paths" :key="p.From + p.To">
                  <td><b>{{ p.From }}</b> → <b>{{ p.To }}</b></td><td>{{ p.Beta }}</td><td>{{ p.Mean }}</td><td>{{ p.SD }}</td><td>{{ p.T }}</td><td>{{ pv(p.P) }}</td>
                  <td>{{ p.CILow }} … {{ p.CIHigh }}</td><td>{{ p.F2 }} <small class="a-muted">({{ f2lbl(p.F2) }})</small></td><td>{{ p.VIF }}</td>
                  <td><span class="a-chip" :class="p.P < 0.05 ? 'hi' : 'lo'">{{ p.P < 0.05 ? 'Diterima' : 'Ditolak' }}</span></td>
                </tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>2. R² &amp; reliabilitas konstruk</h3><span>Alpha &amp; CR ≥ 0.70 · AVE ≥ 0.50</span></div>
              <div class="a-scroll"><table class="a-table">
                <thead><tr><th>Konstruk</th><th>Indikator</th><th>Cronbach alpha</th><th>rho_A</th><th>Composite Reliability (rho_C)</th><th>AVE</th><th>R²</th><th>R² adjusted</th></tr></thead>
                <tbody><tr v-for="r in pls.reliability" :key="r.Name">
                  <td><b>{{ r.Name }}</b></td><td>{{ r.Items }}</td>
                  <td><span class="a-chip" :class="r.Alpha >= 0.7 ? 'hi' : 'lo'">{{ r.Alpha }}</span></td>
                  <td><span class="a-chip" :class="r.RhoA >= 0.7 ? 'hi' : 'lo'">{{ r.RhoA }}</span></td>
                  <td><span class="a-chip" :class="r.RhoC >= 0.7 ? 'hi' : 'lo'">{{ r.RhoC }}</span></td>
                  <td><span class="a-chip" :class="r.AVE >= 0.5 ? 'hi' : 'lo'">{{ r.AVE }}</span></td>
                  <td>{{ r.R2 || '-' }} <small class="a-muted">{{ r2lbl(r.R2) }}</small></td><td>{{ r.R2Adj || '-' }}</td>
                </tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>3. Outer loading &amp; VIF indikator</h3><span>loading ≥ 0.70 · VIF &lt; 5</span></div>
              <div class="a-scroll tall"><table class="a-table">
                <thead><tr><th>Indikator</th><th>Konstruk</th><th>Outer loading</th><th>t-statistik</th><th>p-value</th><th>VIF</th><th>Q²</th></tr></thead>
                <tbody><tr v-for="l in pls.loadings" :key="l.Code">
                  <td><b>{{ l.Code }}</b></td><td>{{ l.Construct }}</td>
                  <td><span class="a-chip" :class="l.Loading >= 0.7 ? 'hi' : 'lo'">{{ l.Loading }}</span></td>
                  <td>{{ l.Boot.T }}</td><td>{{ pv(l.Boot.P) }}</td>
                  <td><span class="a-chip" :class="l.VIF < 5 ? 'hi' : 'lo'">{{ l.VIF }}</span></td>
                  <td>{{ pls.q2_indicator[l.Code] ?? '-' }}</td>
                </tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>4. Validitas diskriminan</h3><span>Fornell-Larcker: diagonal (√AVE) harus lebih besar dari korelasi lain</span></div>
              <div class="a-scroll"><table class="a-table mat">
                <thead><tr><th></th><th v-for="n in pls.names" :key="n">{{ n }}</th></tr></thead>
                <tbody><tr v-for="(row, i) in pls.fornell_larcker" :key="i"><th>{{ pls.names[i] }}</th>
                  <td v-for="(v, j) in row" :key="j" :class="{ diag: i === j }">{{ i >= j ? v : '' }}</td></tr></tbody>
              </table></div>
              <div class="a-card-h" style="margin-top:26px"><h3>HTMT</h3><span>nilai &lt; 0.90 menandakan validitas diskriminan terpenuhi</span></div>
              <div class="a-scroll"><table class="a-table mat">
                <thead><tr><th></th><th v-for="n in pls.names" :key="n">{{ n }}</th></tr></thead>
                <tbody><tr v-for="(row, i) in pls.htmt" :key="i"><th>{{ pls.names[i] }}</th>
                  <td v-for="(v, j) in row" :key="j" :class="i > j ? (v < 0.9 ? 'good' : 'bad') : ''">{{ i > j ? v : '' }}</td></tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>5. Cross loading</h3><span>tiap indikator harus paling tinggi pada konstruknya sendiri</span></div>
              <div class="a-scroll tall"><table class="a-table mat">
                <thead><tr><th></th><th v-for="n in pls.names" :key="n">{{ n }}</th></tr></thead>
                <tbody><tr v-for="l in pls.loadings" :key="l.Code"><th>{{ l.Code }}</th>
                  <td v-for="n in pls.names" :key="n" :class="n === l.Construct ? 'diag' : ''">{{ l.Cross[n] }}</td></tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>6. Efek langsung, tidak langsung &amp; total</h3><span>dengan bootstrap · signifikan jika p &lt; 0.05</span></div>
              <div class="a-scroll tall"><table class="a-table">
                <thead><tr><th>Dari → Ke</th><th>Jenis</th><th>Efek</th><th>Std. dev</th><th>t-statistik</th><th>p-value</th><th>CI 95%</th></tr></thead>
                <tbody><tr v-for="r in effRows" :key="r.key">
                  <td v-if="r.span" :rowspan="r.span"><b>{{ r.from }}</b> → <b>{{ r.to }}</b></td>
                  <td>{{ r.jenis }}</td><td><b>{{ r.s.Orig }}</b></td><td>{{ r.s.SD }}</td><td>{{ r.s.T }}</td>
                  <td><span class="a-chip" :class="r.s.P < 0.05 ? 'hi' : 'lo'">{{ pv(r.s.P) }}</span></td><td>{{ r.s.Lo }} … {{ r.s.Hi }}</td>
                </tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>7. Efek tidak langsung spesifik</h3><span>setiap lintasan mediasi, dengan bootstrap</span></div>
              <div class="a-scroll"><table class="a-table">
                <thead><tr><th>Lintasan</th><th>Efek</th><th>Std. dev</th><th>t-statistik</th><th>p-value</th><th>CI 95%</th></tr></thead>
                <tbody><tr v-for="s in pls.specific" :key="s.Path">
                  <td>{{ s.Path }}</td><td><b>{{ s.Stat.Orig }}</b></td><td>{{ s.Stat.SD }}</td><td>{{ s.Stat.T }}</td>
                  <td><span class="a-chip" :class="s.Stat.P < 0.05 ? 'hi' : 'lo'">{{ pv(s.Stat.P) }}</span></td><td>{{ s.Stat.Lo }} … {{ s.Stat.Hi }}</td>
                </tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>8. Predictive relevance (Q²)</h3><span>blindfolding, omission distance 7 · Q² &gt; 0 berarti model punya relevansi prediktif</span></div>
              <div class="a-scroll"><table class="a-table">
                <thead><tr><th>Konstruk</th><th>SSO</th><th>SSE</th><th>Q² (=1−SSE/SSO)</th><th>Keterangan</th></tr></thead>
                <tbody><tr v-for="q in pls.q2" :key="q.Name"><td><b>{{ q.Name }}</b></td><td>{{ q.SSO }}</td><td>{{ q.SSE }}</td>
                  <td><span class="a-chip" :class="q.Q2 > 0 ? 'hi' : 'lo'">{{ q.Q2 }}</span></td>
                  <td class="a-muted">{{ q.Q2 >= 0.5 ? 'besar' : q.Q2 >= 0.25 ? 'sedang' : q.Q2 > 0 ? 'kecil' : 'tidak relevan' }}</td></tr></tbody>
              </table></div>
            </section>

            <section class="a-card">
              <div class="a-card-h"><h3>9. Model fit</h3><span>SRMR &lt; 0.08 baik · NFI mendekati 1 semakin baik</span></div>
              <div class="a-scroll"><table class="a-table">
                <thead><tr><th>Ukuran</th><th>Saturated model</th><th>Estimated model</th></tr></thead>
                <tbody>
                  <tr><td><b>SRMR</b></td><td><span class="a-chip" :class="pls.fit_saturated.SRMR < 0.08 ? 'hi' : 'lo'">{{ pls.fit_saturated.SRMR }}</span></td><td><span class="a-chip" :class="pls.fit_estimated.SRMR < 0.08 ? 'hi' : 'lo'">{{ pls.fit_estimated.SRMR }}</span></td></tr>
                  <tr><td><b>d_ULS</b></td><td>{{ pls.fit_saturated.DULS }}</td><td>{{ pls.fit_estimated.DULS }}</td></tr>
                  <tr><td><b>Chi-square</b></td><td>{{ pls.fit_saturated.Chi2 }}</td><td>{{ pls.fit_estimated.Chi2 }}</td></tr>
                  <tr><td><b>NFI</b></td><td>{{ pls.fit_saturated.NFI }}</td><td>{{ pls.fit_estimated.NFI }}</td></tr>
                </tbody>
              </table></div>
              <p class="a-muted" style="margin:12px 0 0">Saturated model sama persis dengan SmartPLS. Estimated model selisihnya kecil karena pendekatan matriks implied sedikit berbeda (SRMR ±0.0003). d_G tidak ditampilkan.</p>
            </section>
          </template>
        </template>

        <!-- ===== DATA ===== -->
        <template v-else>
          <div class="a-tool">
            <div><h2>Data responden</h2><p>{{ shown.length }} orang ditemukan</p></div>
            <input v-model="q" class="a-search" placeholder="🔍  Cari nama, NIM, jurusan, fakultas..." />
          </div>
          <section class="a-card a-tablecard">
            <div class="a-scroll"><table class="a-table">
              <thead><tr><th>Responden</th><th>Jurusan</th><th>Fakultas</th><th>Angkatan</th><th>Rata-rata</th><th></th></tr></thead>
              <tbody>
                <tr v-for="r in rows" :key="r.id">
                  <td><div class="a-who"><span class="a-av" :style="{ background: `hsl(${hue(r.nama)} 65% 45%)` }">{{ ini(r.nama) }}</span><div><b>{{ r.nama }}</b><small>{{ r.nim }}</small></div></div></td>
                  <td>{{ r.jurusan }}</td>
                  <td>{{ r.fakultas }}</td>
                  <td><span class="a-pill">{{ r.angkatan || '-' }}</span></td>
                  <td><span class="a-chip" :class="avg(r) ? tone(avg(r)) : 'none'">{{ avg(r) ? avg(r).toFixed(2) : '-' }}</span></td>
                  <td class="r"><button class="a-btn sm" @click="open(r)">Lihat / Edit</button></td>
                </tr>
                <tr v-if="!rows.length"><td colspan="6" class="a-empty">Tidak ada data yang cocok.</td></tr>
              </tbody>
            </table></div>
          </section>
          <div class="a-pager">
            <button class="a-btn sm" :disabled="page <= 1" @click="page--">← Sebelumnya</button>
            <span>Halaman <b>{{ page }}</b> dari {{ pages }}</span>
            <button class="a-btn sm" :disabled="page >= pages" @click="page++">Berikutnya →</button>
          </div>
        </template>
      </main>

      <!-- EDIT -->
      <div v-if="edit" class="a-modal" @click.self="edit = null">
        <form class="a-dlg" @submit.prevent="save">
          <div class="a-dlg-h">
            <span class="a-av lg" :style="{ background: `hsl(${hue(edit.nama)} 65% 45%)` }">{{ ini(edit.nama) }}</span>
            <div><h3>{{ edit.nama }}</h3><small>Responden #{{ edit.id }} · {{ edit.nim }}</small></div>
            <button type="button" class="a-x" @click="edit = null">✕</button>
          </div>
          <div class="a-dlg-b">
            <h4>Data diri</h4>
            <div class="a-fields">
              <label>Nama<input v-model="edit.nama" required /></label>
              <label>NIM<input v-model="edit.nim" required /></label>
              <label>Jurusan<input v-model="edit.jurusan" required /></label>
              <label>Fakultas<input v-model="edit.fakultas" required /></label>
              <label>Angkatan<input v-model.number="edit.angkatan" type="number" min="1990" max="2100" /></label>
              <label v-for="(o, k) in opt" :key="k">{{ LABEL[k] }}
                <select v-model="edit[k]"><option :value="null">-</option><option v-for="v in o" :key="v">{{ v }}</option></select>
              </label>
            </div>
            <h4>Jawaban kuesioner <small>isi angka 1 sampai 7</small></h4>
            <div v-for="(c, ci) in Object.keys(NAMA)" :key="c" class="a-group" :style="{ '--c': WARNA[ci] }">
              <div class="a-group-t"><i></i>{{ NAMA[c] }} <em>{{ c }}</em></div>
              <div class="a-ans"><label v-for="i in items.filter(x => x.construct === c)" :key="i.code" :title="i.statement">{{ i.code }}
                <input v-model.number="edit.answers[i.code]" type="number" min="1" max="7" required /></label></div>
            </div>
            <p v-if="msg" class="a-err">{{ msg }}</p>
          </div>
          <div class="a-acts">
            <button type="button" class="a-btn danger" @click="remove">Hapus</button>
            <span></span>
            <button type="button" class="a-btn" @click="edit = null">Batal</button>
            <button class="a-btn a-primary" :disabled="saving">{{ saving ? 'Menyimpan...' : 'Simpan perubahan' }}</button>
          </div>
        </form>
      </div>
    </template>
  </div>
</template>

<style scoped>
.a-root{min-height:100vh;background:#f3f5f9;color:#14233b;font-size:15px;line-height:1.5}
.a-root *{box-sizing:border-box}
.a-wrap{max-width:1180px;margin:auto;padding:0 28px}
.a-err{color:#e11d48;margin:8px 0 0;font-size:.9rem}
button{font-family:inherit}

/* tombol */
.a-btn{border:1px solid #d5dce6;background:#fff;color:#14233b;border-radius:10px;padding:10px 18px;font-weight:700;cursor:pointer;margin:0;transition:.15s}
.a-btn:hover{transform:translateY(-1px);box-shadow:0 4px 12px #14233b14}.a-btn:disabled{opacity:.5;cursor:not-allowed;transform:none;box-shadow:none}
.a-btn.sm{padding:7px 14px;font-size:.82rem;border-radius:8px}
.a-btn.danger{color:#e11d48;border-color:#fbc4cf;background:#fff5f7}
.a-btn.ghost{background:#ffffff1c;border-color:#ffffff40;color:#fff}.a-btn.ghost:hover{background:#ffffff33}
.a-primary{background:linear-gradient(135deg,#14b8a6,#0e8f83);border-color:transparent;color:#fff}

/* login */
.a-loginwrap{min-height:100vh;display:grid;place-items:center;padding:20px;background:radial-gradient(1000px 500px at 10% -10%,#14b8a655,transparent),radial-gradient(800px 500px at 100% 110%,#6366f155,transparent),#0f2a43}
.a-login{width:min(400px,100%);background:#fff;border-radius:20px;padding:36px;display:grid;gap:14px;box-shadow:0 30px 80px #0006}
.a-login h1{margin:6px 0 0;font-size:1.7rem;letter-spacing:-.02em;line-height:1.2}
.a-login p{margin:0;color:#627d98}
.a-login label{display:grid;gap:6px;font-weight:700;font-size:.82rem;color:#486581}
.a-login input{padding:13px 14px;border:1.5px solid #d5dce6;border-radius:10px;font-size:1rem;outline:none}.a-login input:focus{border-color:#14b8a6}
.a-logo{width:48px;height:48px;border-radius:14px;background:linear-gradient(135deg,#14b8a6,#6366f1);color:#fff;display:grid;place-items:center;font-weight:800;font-size:1.4rem}
.a-logo.sm{width:30px;height:30px;border-radius:9px;font-size:1rem}

/* hero */
.a-hero{background:radial-gradient(700px 300px at 85% -20%,#14b8a666,transparent),radial-gradient(500px 300px at 0% 120%,#6366f155,transparent),#0f2a43;color:#fff;padding:20px 0 90px}
.a-nav{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:40px}
.a-brand{display:flex;align-items:center;gap:10px;font-weight:800}
.a-act{display:flex;gap:8px}
.a-hero h1{font-size:clamp(2rem,4.5vw,3.2rem);letter-spacing:-.03em;line-height:1.1;margin:0 0 10px}
.a-hero h1 em{font-family:Georgia,serif;font-weight:400;color:#d7f45b}
.a-hero p{margin:0 0 26px;color:#c3d3e0;max-width:560px}
.a-tabs{display:inline-flex;gap:6px;background:#ffffff18;padding:5px;border-radius:14px}
.a-tabs button{border:0;background:none;color:#d3e0ea;padding:10px 20px;border-radius:10px;font-weight:700;cursor:pointer;margin:0}
.a-tabs button.on{background:#fff;color:#0f2a43}

.a-main{margin-top:-60px;padding-bottom:70px;display:grid;gap:22px}

/* kpi */
.a-kpis{display:grid;grid-template-columns:1.6fr 1fr 1fr 1.2fr;gap:18px}
.a-kpi{background:#fff;border-radius:18px;padding:22px;box-shadow:0 10px 30px #14233b14;display:flex;align-items:center;gap:20px}
.a-kpi small{display:block;color:#627d98;font-size:.82rem;font-weight:600}
.a-kpi b{display:block;font-size:2.1rem;line-height:1.15;letter-spacing:-.03em}.a-kpi b span{font-size:1rem;color:#94a3b8;font-weight:600}
.a-kpi b.sm{font-size:1.02rem;margin-top:8px;letter-spacing:0}
.a-kpi em{font-style:normal;color:#0e8f83;font-weight:700;font-size:.85rem}
.a-kpi.tile{display:block;position:relative;overflow:hidden}
.a-kpi.tile .ico{display:grid;place-items:center;width:42px;height:42px;border-radius:12px;font-size:1.2rem;margin-bottom:12px}
.t1 .ico{background:#ccfbf1}.t2 .ico{background:#e0e7ff}.t3 .ico{background:#fef3c7}
.a-donut{width:112px;height:112px;flex:none;transform:rotate(-90deg)}
.a-donut circle{fill:none;stroke-width:12}.a-donut .trk{stroke:#e6edf5}
.a-donut .val{stroke:#14b8a6;stroke-linecap:round;transition:stroke-dashoffset .8s}
.a-donut text{transform:rotate(90deg);transform-origin:65px 65px;font-size:26px;font-weight:800;fill:#14233b}

/* kartu */
.a-card{background:#fff;border-radius:18px;padding:24px;box-shadow:0 10px 30px #14233b10}
.a-card-h{display:flex;justify-content:space-between;align-items:baseline;gap:12px;margin-bottom:18px}
.a-card-h h3{margin:0;font-size:1.08rem}.a-card-h span{color:#94a3b8;font-size:.82rem}
.a-two{display:grid;grid-template-columns:1.2fr 1fr;gap:22px;align-items:start}
.a-stack{display:grid;gap:22px}

/* bar horizontal */
.a-line{display:grid;grid-template-columns:minmax(110px,190px) 1fr 40px;gap:14px;align-items:center;padding:7px 0}
.a-lbl{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:.9rem;color:#334e68}
.a-line b{text-align:right}
.a-bar{background:#edf1f6;border-radius:99px;height:10px;overflow:hidden}
.a-bar i{display:block;height:100%;border-radius:99px;min-width:4px;transition:width .6s}

/* kolom bulan + hari */
.a-cols{display:flex;gap:12px;align-items:flex-end;height:200px}
.a-col{flex:1;height:100%;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;gap:8px}
.a-col b{font-size:.95rem}.a-col span{font-size:.82rem;color:#627d98;font-weight:600}
.a-col-bar{width:100%;max-width:74px;flex:1;display:flex;align-items:flex-end;min-height:0}
.a-col-bar i{display:block;width:100%;border-radius:10px 10px 4px 4px;background:linear-gradient(180deg,#14b8a6,#0e8f83)}
.a-days-t{margin:26px 0 10px;font-weight:700;font-size:.9rem}.a-days-t small{font-weight:500;color:#94a3b8}
.a-days{display:flex;align-items:flex-end;gap:3px;height:90px;border-bottom:1.5px solid #dbe3ec}
.a-days i{flex:1;min-width:2px;background:#a7e3dc;border-radius:3px 3px 0 0}.a-days i:hover{background:#0e8f83}
.a-days-ax{display:flex;justify-content:space-between;font-size:.76rem;color:#94a3b8;margin-top:6px}

/* variabel */
.a-vars{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:14px}
.a-var{border:1px solid #e6edf5;border-radius:14px;padding:16px;display:grid;gap:10px}
.a-var-top{display:flex;justify-content:space-between;align-items:baseline}
.a-var-top b{font-size:1.6rem;letter-spacing:-.03em}.a-var-top em{font-style:normal;font-weight:800;color:var(--c);background:color-mix(in srgb,var(--c) 14%,white);padding:2px 10px;border-radius:99px;font-size:.78rem}
.a-var .a-bar i{background:var(--c)}.a-var span{font-size:.85rem;color:#627d98}

/* orang */
.a-people{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:6px 22px}
.a-person{display:flex;align-items:center;gap:12px;padding:10px 0;border-bottom:1px solid #eef2f6}
.a-person b,.a-who b{display:block;font-size:.92rem}.a-person small,.a-who small{display:block;color:#7b8ba0;font-size:.78rem}
.a-av{width:38px;height:38px;border-radius:50%;display:grid;place-items:center;color:#fff;font-weight:800;font-size:.8rem;flex:none}.a-av.lg{width:52px;height:52px;font-size:1rem}

/* data */
.a-tool{display:flex;justify-content:space-between;align-items:flex-end;gap:16px;flex-wrap:wrap;color:#fff}
.a-tool h2{margin:0;font-size:1.5rem;color:#fff}.a-tool p{margin:2px 0 0;color:#c3d3e0}
.a-search{padding:13px 16px;border:0;border-radius:12px;width:380px;max-width:100%;font-size:.95rem;box-shadow:0 8px 24px #0003;outline:none}
.a-tablecard{padding:6px}
.a-scroll{overflow-x:auto}
.a-table{width:100%;border-collapse:collapse;font-size:.9rem}
.a-table th{text-align:left;padding:14px 16px;font-size:.74rem;text-transform:uppercase;letter-spacing:.06em;color:#7b8ba0}
.a-table td{padding:12px 16px;border-top:1px solid #eef2f6;white-space:nowrap}.a-table td.r{text-align:right}
.a-table tbody tr:hover{background:#f7fafc}
.a-who{display:flex;align-items:center;gap:12px}
.a-plsbar{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
.a-note{font-size:.9rem;color:#486581;background:#f0fdfa;border:1px solid #99f6e4}
.a-table.mat th,.a-table.mat td{text-align:center;padding:9px 12px}.a-table.mat tbody th{text-align:left;background:#f8fafc;color:#14233b;font-size:.82rem;text-transform:none;letter-spacing:0}
.a-table.mat td.diag{background:#e0f2fe;font-weight:800}.a-table.mat td.good{background:#dcfce7;color:#15803d}.a-table.mat td.bad{background:#ffe4e6;color:#be123c;font-weight:800}
.a-pill{background:#e0e7ff;color:#3730a3;padding:3px 11px;border-radius:99px;font-weight:700;font-size:.8rem}
.a-chip{padding:3px 11px;border-radius:99px;font-weight:800;font-size:.8rem}
.a-chip.none{background:#eef2f6;color:#94a3b8}
.a-chip.hi{background:#dcfce7;color:#15803d}.a-chip.mid{background:#fef3c7;color:#b45309}.a-chip.lo{background:#ffe4e6;color:#be123c}
.a-empty{text-align:center;color:#94a3b8;padding:40px!important}
.a-pager{display:flex;justify-content:center;align-items:center;gap:18px;color:#486581}

/* modal */
.a-modal{position:fixed;inset:0;background:#0f2a43bb;backdrop-filter:blur(4px);display:grid;place-items:center;padding:16px;z-index:30}
.a-dlg{background:#fff;border-radius:20px;width:min(860px,100%);max-height:92vh;display:flex;flex-direction:column;overflow:hidden;box-shadow:0 30px 80px #0006}
.a-dlg-h{display:flex;align-items:center;gap:16px;padding:20px 24px;background:#f3f5f9;border-bottom:1px solid #e6edf5}
.a-dlg-h h3{margin:0;font-size:1.2rem}.a-dlg-h small{color:#627d98}.a-dlg-h>div{flex:1}
.a-x{border:0;background:#e6edf5;width:34px;height:34px;border-radius:50%;cursor:pointer;font-size:.9rem;margin:0}
.a-dlg-b{padding:8px 24px 20px;overflow:auto}
.a-dlg h4{margin:22px 0 12px;font-size:.95rem}.a-dlg h4 small{font-weight:500;color:#94a3b8;margin-left:6px}
.a-fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:14px}
.a-fields label,.a-ans label{display:grid;gap:5px;font-size:.76rem;font-weight:700;color:#486581}
.a-fields input,.a-fields select,.a-ans input{padding:10px 12px;border:1.5px solid #d5dce6;border-radius:10px;font-weight:500;font-size:.95rem;color:#14233b;width:100%;outline:none;background:#fff}
.a-fields input:focus,.a-fields select:focus,.a-ans input:focus{border-color:#14b8a6}
.a-group{margin-bottom:16px}
.a-group-t{display:flex;align-items:center;gap:8px;font-size:.85rem;font-weight:700;margin-bottom:8px}
.a-group-t i{width:10px;height:10px;border-radius:50%;background:var(--c)}.a-group-t em{font-style:normal;color:#94a3b8;font-weight:600}
.a-ans{display:grid;grid-template-columns:repeat(auto-fill,minmax(84px,104px));gap:10px}
.a-acts{display:flex;gap:10px;align-items:center;padding:16px 24px;border-top:1px solid #e6edf5;background:#fff}.a-acts span{flex:1}

@media (max-width:900px){
  .a-kpis{grid-template-columns:1fr 1fr}.a-kpis .a-kpi:first-child{grid-column:1/-1}
  .a-two{grid-template-columns:1fr}
}
@media (max-width:560px){
  .a-wrap{padding:0 16px}.a-kpis{grid-template-columns:1fr}
  .a-line{grid-template-columns:100px 1fr 34px;gap:10px}.a-hero{padding-bottom:80px}
}
</style>
