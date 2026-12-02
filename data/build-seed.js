// Bangun ../seed.sql dari mhs.json (hasil parse PDF) + jawaban di Uji Test1.xlsx.
// Pakai: NODE_PATH=<folder node_modules berisi xlsx> node build-seed.js
const fs=require('fs'),X=require('xlsx');
const byNim=(a,b)=>a.nim.localeCompare(b.nim);const raw=JSON.parse(fs.readFileSync('mhs.json','utf8'));
// 24sabtu+31sabtu selalu masuk; sisa kuota (jumlah jawaban di Excel) diisi dari pengunjung.pdf urut NIM
const LIMIT=267;const lama=raw.filter(x=>x.old).sort(byNim),baru=raw.filter(x=>!x.old).sort(byNim);
const FAK={Hukum:'Hukum',Kenotariatan:'Hukum',Manajemen:'Ekonomika dan Bisnis','Bisnis Digital':'Ekonomika dan Bisnis',Ekonomi:'Ekonomika dan Bisnis','Ekonomi Islam':'Ekonomika dan Bisnis',Akuntansi:'Ekonomika dan Bisnis',
'Sastra Indonesia':'Ilmu Budaya','Sastra Inggris':'Ilmu Budaya','Bahasa dan Kebudayaan Jepang':'Ilmu Budaya','Ilmu Linguistik':'Ilmu Budaya',Sejarah:'Ilmu Budaya','Ilmu Perpustakaan':'Ilmu Budaya','Antropologi Sosial':'Ilmu Budaya',
'Administrasi Publik':'Ilmu Sosial dan Ilmu Politik','Administrasi Bisnis':'Ilmu Sosial dan Ilmu Politik','Ilmu Komunikasi':'Ilmu Sosial dan Ilmu Politik',Psikologi:'Psikologi','Pendidikan Profesi Psikologi':'Psikologi',
Arsitektur:'Teknik','Pendidikan Profesi Arsitek':'Teknik','Teknik Industri':'Teknik','Teknik Lingkungan':'Teknik','Teknik Perkapalan':'Teknik','Teknik Geologi':'Teknik','Teknik Geodesi':'Teknik','Teknik Sipil':'Teknik','Teknik Kimia':'Teknik',
Kedokteran:'Kedokteran','Pendidikan Profesi Dokter':'Kedokteran','Gizi Klinis':'Kedokteran','Penyakit Dalam':'Kedokteran',
Peternakan:'Peternakan dan Pertanian','Teknologi Pangan':'Peternakan dan Pertanian',Agroekoteknologi:'Peternakan dan Pertanian',Agribisnis:'Peternakan dan Pertanian',
Fisika:'Sains dan Matematika',Statistika:'Sains dan Matematika',Matematika:'Sains dan Matematika',Biologi:'Sains dan Matematika',Informatika:'Sains dan Matematika',
'Ilmu Pemerintahan':'Ilmu Sosial dan Ilmu Politik','Teknik Mesin':'Teknik','Teknik Elektro':'Teknik','Teknik Komputer':'Teknik','Wilayah dan Kota':'Teknik',Kimia:'Sains dan Matematika',Bioteknologi:'Sains dan Matematika','Ilmu Kelautan':'Perikanan dan Ilmu Kelautan',Oseanografi:'Perikanan dan Ilmu Kelautan',Farmasi:'Kesehatan Masyarakat',Keperawatan:'Kesehatan Masyarakat',Gizi:'Kesehatan Masyarakat','Kesehatan Masyarakat':'Kesehatan Masyarakat'};
// tambahan dari pengumuman beasiswa (KIP-K 2022) sampai total TARGET; dipilih acak deterministik dari prodi yang dikenali
const TARGET=332;let sb=7;const rb=()=>{sb=(sb+0x6D2B79F5)|0;let t=Math.imul(sb^sb>>>15,1|sb);t=t+Math.imul(t^t>>>7,61|t)^t;return((t^t>>>14)>>>0)/4294967296};
const dipakai=new Set([...lama,...baru].map(x=>x.nim));
const kip=JSON.parse(fs.readFileSync('beasiswa.json','utf8')).filter(x=>!dipakai.has(x.nim)&&FAK[x.inst.replace(/\s+(S1|S2|S3|D3|D4)$/,'')]).sort(byNim);
for(let i=kip.length-1;i>0;i--){const j=Math.floor(rb()*(i+1));[kip[i],kip[j]]=[kip[j],kip[i]]}
const mhs=[...lama,...baru,...kip.slice(0,Math.max(0,TARGET-lama.length-baru.length))].sort(byNim);
const split=s=>{s=s.replace(/^(S1|S2|S3)\s+(.*)$/,'$2 $1');const m=s.match(/^(.*?)\s*(S1|S2|S3|Sp-1)?$/);return{jur:m[1].trim(),jen:m[2]||null}};
// tebak jurusan NIM tanpa data: jurusan terbanyak pada NIM berawalan 5 digit yang sama
const byPre={};for(const r of mhs)if(r.inst){const p=r.nim.slice(0,5);(byPre[p]=byPre[p]||{})[r.inst]=(byPre[p][r.inst]||0)+1}
const guess=nim=>{const o=byPre[nim.slice(0,5)];return o?Object.entries(o).sort((a,b)=>b[1]-a[1])[0][0]:null};
const w=X.readFile('Uji Test1.xlsx');const rows=X.utils.sheet_to_json(w.Sheets.complete,{header:1});
const o=rows.findIndex(r=>r[0]==='Indicator data (original)');
const h=o+rows.slice(o).findIndex(r=>r[0]==='Case index');const codes=rows[h].slice(1);
const ans=[];for(let i=h+1;rows[i]&&rows[i].length;i++)ans.push(rows[i].slice(1));
const q=s=>s==null?'NULL':"'"+String(s).replace(/\\/g,'\\\\').replace(/'/g,"''")+"'";
let sd=2026;const rnd=()=>{sd=(sd+0x6D2B79F5)|0;let t=Math.imul(sd^sd>>>15,1|sd);t=t+Math.imul(t^t>>>7,61|t)^t;return((t^t>>>14)>>>0)/4294967296};
// tanggal isi acak (deterministik) antara 1 Apr - 31 Okt 2026, jam 07-16
const tgl=()=>{const d=new Date(Date.UTC(2026,3,1+Math.floor(rnd()*214),7+Math.floor(rnd()*10),Math.floor(rnd()*60),Math.floor(rnd()*60)));return d.toISOString().slice(0,19).replace('T',' ')};
const n=mhs.length;let unk=0,g=0;const out=[];
out.push('USE db_kuisioner;','-- Seeder dibuat otomatis oleh data/build-seed.js. Nama di PDF masih asli: ganti sebelum dipublikasikan.','SET FOREIGN_KEY_CHECKS=0;','TRUNCATE answers;','TRUNCATE respondents;','SET FOREIGN_KEY_CHECKS=1;');
for(let i=0;i<n;i++){
 const r=mhs[i];r.nama=r.nama.split(/\s{2,}/)[0];let inst=r.inst;if(!inst){inst=guess(r.nim);g++}
 let jur=null,jen=null,fak=null;if(inst){const s=split(inst.replace(/,.*$/,''));jur=Object.keys(FAK).find(k=>k.toLowerCase()===s.jur.toLowerCase())||s.jur;jen={S1:'Sarjana (S1)',S2:'Magister (S2)',S3:'Doktor (S3)'}[s.jen]||null;fak=FAK[jur]||null}
 if(!jur||!fak)unk++;
 const ang=2000+parseInt(r.nim.slice(6,8),10);
 out.push(`INSERT INTO respondents (id,nama,nim,jurusan,fakultas,angkatan,jenjang,consent,submitted_at) VALUES (${i+1},${q(r.nama)},${q(r.nim)},${q(jur||'Tidak diketahui')},${q(fak||'Tidak diketahui')},${ang},${q(jen)},1,'${tgl()}');`);
 if(ans[i])out.push(`INSERT INTO answers (respondent_id,item_code,value) VALUES ${codes.map((c,k)=>`(${i+1},'${c}',${ans[i][k]})`).join(',')};`);
}
fs.writeFileSync('../seed.sql',out.join('\n')+'\n');
console.log({responden:n,jawabanTersedia:ans.length,jurusanDitebak:g,jurusanAtauFakultasTakDikenal:unk});
