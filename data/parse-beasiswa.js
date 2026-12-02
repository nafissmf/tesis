const fs=require('fs');const o=new Map();
for(const l of fs.readFileSync('beasiswa.txt','utf8').split(/\r?\n/)){
 const t=l.match(/^\s*\d+\s+(.+?)\s+(\d{14})\s+(?:\d{4,5}\s*-\s*)?(.+?)(?:\s{2,}\S.*)?$/);
 if(!t||o.has(t[2]))continue;
 let p=t[3].replace(/\s+(SNMPTN|SBMPTN|UM S1|UM)\s*$/,'').trim();
 const j=p.match(/^(S1|S2|S3|D3|D4)\s+(.*)$/);
 o.set(t[2],{nim:t[2],nama:t[1].trim(),inst:j?`${j[2]} ${j[1]}`:`${p} S1`,beasiswa:true});
}
const a=[...o.values()];const ex=new Set(require('./mhs.json').map(x=>x.nim));
console.log('unik',a.length,'baru',a.filter(x=>!ex.has(x.nim)).length);
const p={};a.forEach(x=>p[x.inst]=(p[x.inst]||0)+1);console.log(JSON.stringify(p));
fs.writeFileSync('beasiswa.json',JSON.stringify(a));
