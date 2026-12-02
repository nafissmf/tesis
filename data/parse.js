const fs=require('fs');const m=new Map();
for(const f of ['24sabtu.txt','31sabtu.txt','pengunjung.txt']){
 for(const l of fs.readFileSync(f,'utf8').split('\n')){
  const t=l.match(/^\s*(\d{14})\s+(.+?)\s{2,}(?:(MAHASISWA)\s{2,}(.+?)\s{2,})?\d{4}-\d\d-\d\d/);
  if(!t)continue;
  const r=m.get(t[1])||{nim:t[1],nama:t[2].trim(),inst:'',old:f!=='pengunjung.txt'};
  if(t[4])r.inst=t[4].trim(); m.set(t[1],r);
 }}
const a=[...m.values()];
console.log('unik:',a.length,'tanpa jurusan:',a.filter(x=>!x.inst).length);
fs.writeFileSync('mhs.json',JSON.stringify(a));
