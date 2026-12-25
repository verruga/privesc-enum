# linux privesc enumerator (go) - guided roadmap

target: tool kecil, akurat, gampang dibaca. bukan saingan linpeas.
prinsip: **guided learning by doing.** tiap langkah = konsep singkat -> lu nulis sendiri -> checkpoint -> pertanyaan refleksi.
jangan copy-paste blok kode dari sini. ketik ulang pakai pemahaman lu sendiri. kalau stuck, itu sinyal buat nanya, bukan nyerah.

---

## apa yang lu bangun (baca ini dulu, jangan skip)

privilege escalation (privesc) = teknik naik dari user biasa ke root di linux, biasanya lewat **misconfig** yang ditinggal admin:
- binary suid yang punya fitur buat jalanin perintah lain -> bisa spawn shell/baca file sebagai root
- cron job yang file-nya bisa lu tulis -> root jalanin kode lu tanpa sadar
- sudo yang kebanyakan izin -> lu dikasih jalan pintas ke root

ngecek semua itu manual itu lambat. tool enumerasi (contoh terkenal: linpeas) ngejalanin semua pengecekan sekali jalan dan ngasih daftar temuan. **project lu = versi kecil dari itu**, 5 check, rapi, akurat.

tiap check polanya sama: **cari** sesuatu di sistem -> **nilai** apakah berbahaya (biasanya dicocokin ke gtfobins, daftar binary yang diketahui bisa disalahgunain) -> **laporin** sebagai satu `Finding`.

definition of done:
- [ ] 5 check: suid/sgid, writable cron, sudo misconfig, capabilities, world-writable di path penting
- [ ] output plain text + `--json`
- [ ] test (unit test parser + docker lab)
- [ ] readme (masalah, install, contoh output, perbandingan jujur vs linpeas)
- [ ] github release binary linux amd64/arm64
- [ ] writeup pendek

kalau waktu abis: potong jumlah check, **jangan** potong readme/release.

---

## tahap 0: setup (selesai)

- [x] wsl2 + go + git + ssh + repo `privesc-enum` di github

---

## tahap 1: check #1 - suid scanner, versi paling kecil

### konsep yang kepake
- `os.FileMode`: tiap file punya "mode" yang nyimpen permission + flag spesial (termasuk suid) sebagai bit
- bit suid dicek pakai bitwise AND (`&`), sama kayak soal "shift/bitwise" di tour: kalau bit itu nyala, hasil AND-nya bukan nol
- `filepath.WalkDir`: cara standar go buat "jalan" ke semua file di sebuah folder, termasuk subfolder, sambil manggil fungsi lu di tiap file yang ketemu

### tugas
bikin `main.go` di `~/privesc-enum` yang:
1. jalan ke semua file di `/usr/bin` (boleh pakai folder lain buat tes, tapi `/usr/bin` paling gampang dibandingin)
2. buat tiap file, cek apakah bit suid-nya nyala
3. kalau nyala, print path-nya

### langkah mikir (bukan kode jadi)
- `filepath.WalkDir(root, fn)` minta kamu kasih fungsi `fn` yang dipanggil tiap file ketemu. fungsi itu dapet `path` (lokasinya), `d` (info dasar: nama, apakah folder), dan `err` (kalau ada masalah akses)
- di dalem `fn`, kalau itu folder (`d.IsDir()`), biasanya lu `return nil` aja (lanjut, gak usah diproses)
- buat ngecek suid, lu butuh info permission lengkap, bukan cuma dari `d`. itu didapet dari `d.Info()`, yang ngembaliin `(info, err)`
- `info.Mode()` ngembaliin `os.FileMode`. go punya konstanta `os.ModeSetuid` yang persis nunjuk ke bit suid
- cek bit nyala: `info.Mode() & os.ModeSetuid != 0`. ini sama kayak latihan bitwise sebelumnya: AND dua angka, kalau hasilnya bukan nol, bit itu nyala di kedua operand

### cek pemahaman (jawab sebelum nulis kode)
1. kenapa `WalkDir` butuh fungsi sebagai argumen, bukan sekadar manggil dan dapet list file balik?
2. apa bedanya `d` (dari parameter `WalkDir`) dan `info` (dari `d.Info()`)? kenapa dua-duanya dibutuhin?

jawab dulu pakai kata-kata sendiri, baru lanjut nulis. kalau salah, gpp, itu bahan diskusi.

### checkpoint
```bash
go run main.go
find /usr/bin -perm -4000 2>/dev/null
```
list yang keluar harus sama persis. kalau beda, bandingin satu-satu, itu cara debug paling murah di tahap ini.

### commit
```bash
git add .
git commit -m "check#1: basic suid scan on /usr/bin"
git push
```

---

## tahap 2: check #1 - scan seluruh filesystem + cocokin gtfobins

### konsep baru
- scan `/usr/bin` doang gak cukup, suid bisa ada di mana aja. tapi scan `/` penuh bakal nabrak `/proc` dan `/sys` (folder virtual, bukan file beneran, bisa bikin program lu lambat atau nyasar)
- gtfobins (gtfobins.github.io) itu daftar binary yang diketahui, lewat fitur bawaannya, bisa dipakai buat spawn shell atau baca/tulis file sebagai root kalau dia suid. bukan semua suid itu bahaya (`passwd` suid itu normal), yang bahaya itu yang **ada fitur buat jalanin perintah lain atau akses file sembarang** (`find`, `vim`, `python`, dll)

### tugas
1. ganti root scan dari `/usr/bin` ke `/`, tapi skip `/proc` dan `/sys` (hint: di dalem fungsi `WalkDir`, kalau `path` itu salah satu dari keduanya dan `d.IsDir()`, return error khusus `filepath.SkipDir` biar `WalkDir` gak masuk ke situ)
2. bikin daftar nama binary yang ada di gtfobins kelas "suid" (cek websitenya, ambil ~10-15 nama yang paling umum: `find`, `vim`, `python`, `nmap`, `cp`, dll). simpen di struktur data yang cocok buat "cek apakah X ada di daftar ini dengan cepat" - inget materi tour soal ini, ada dua kandidat (slice vs sesuatu yang lain), pikirin mana yang lebih cocok dan kenapa
3. pas nemu file suid, cek nama file-nya (bukan path lengkap, `filepath.Base(path)`) ada di daftar itu atau nggak, dan tandain di output

### cek pemahaman
1. kenapa `/proc` dan `/sys` perlu di-skip? (mikirin: itu folder isinya apa, bukan file beneran)
2. kenapa pakai map buat daftar gtfobins lebih masuk akal daripada loop manual ngecek satu-satu di slice?

### checkpoint
```bash
go run main.go
```
output harus nunjukin semua suid di sistem, dengan tanda beda buat yang ada di gtfobins vs yang normal. bandingin sebagian hasil manual ke gtfobins.github.io buat mastiin taggingnya bener.

### commit
```bash
git commit -am "check#1: full filesystem scan + gtfobins tagging"
git push
```

---

## tahap 3: struct `Finding` + rapihin output

### konsep baru
- sekarang output lu masih `fmt.Println` acak. project yang serius butuh **struktur data yang konsisten** buat tiap temuan, biar nanti gampang di-convert ke json dan gampang ditambahin check baru
- ini saatnya nulis struct `Finding` (field: check apa, severity apa, path mana, detail apa)

### tugas
1. definisikan struct `Finding` dengan field yang menurut lu perlu (minimal: nama check, severity, path, detail/alasan)
2. ganti print manual jadi: kumpulin semua temuan ke `[]Finding` dulu, baru di akhir, loop dan print semuanya
3. severity-nya tentuin sendiri aturannya: suid yang ada di gtfobins = berapa? yang gak ada = berapa?

### cek pemahaman
1. kenapa mengumpulkan dulu ke slice, baru print di akhir, lebih baik daripada print langsung pas ketemu?
2. field di struct lu, yang mana yang harus kapital (exported) dan kenapa? (hint: inget pembahasan soal akses antar package dan json tag)

### checkpoint
tool jalan, dan hasilnya sekarang berupa list of `Finding` yang diprint rapi, bukan baris teks lepas.

### commit
```bash
git commit -am "check#1: structured Finding output"
git push
```

**di titik ini check #1 selesai. lanjut ke check berikutnya cuma kalau lu bisa jelasin ke diri sendiri: apa yang dicari, kenapa berbahaya, dan gimana cara nilai severity-nya. kalau belum yakin, review dulu sebelum lanjut.**

---

## tahap 4: refactor ke interface `Check`

### konsep baru
ini saatnya interface yang lu pelajari di tour benar-benar kepake. alih-alih tiap check jadi kode lepas di `main`, tiap check jadi tipe sendiri yang punya method yang sama bentuknya:

```
Check itu "apa pun yang punya method Name() string dan Run() ([]Finding, error)"
```

dengan ini, `main` nanti cuma: bikin list `[]Check` isinya `SuidCheck{}`, `CronCheck{}`, dll, terus loop manggil `.Run()` ke semuanya, tanpa peduli isi masing-masing beda.

### tugas
1. definisikan interface `Check` (dua method seperti di atas)
2. bikin tipe `SuidCheck` (struct, boleh kosong dulu), lalu tempelin method `Name()` dan `Run()` ke situ, isi `Run()` dipindahin dari kode scan suid lu yang udah jalan
3. di `main`, bikin `[]Check{SuidCheck{}}`, loop, panggil `Run()`, kumpulin semua `Finding`

### cek pemahaman
1. tanpa interface, kalau mau nambah check baru, bagian `main` lu harus diapain? dengan interface, bedanya apa?
2. `Run()` method-nya nempel ke `SuidCheck`, bukan fungsi bebas. keuntungan apa yang didapet dari itu dibanding bikin fungsi `RunSuidCheck()` biasa?

### checkpoint
tool jalan sama persis kayak sebelum refactor, tapi strukturnya sekarang modular. output harus identik dengan tahap 3.

### commit
```bash
git commit -am "refactor: Check interface, SuidCheck implements it"
git push
```

---

## tahap 5: check #2 - writable cron

### konsep yang kepake
- cron itu scheduler bawaan linux: `/etc/crontab`, `/etc/cron.d/*`, `/etc/cron.daily/*`, dll, isinya perintah yang dijalanin otomatis, biasanya sebagai root
- kalau salah satu file itu **bisa ditulis** oleh user biasa (world-writable, atau writable oleh grup yang lu ikutin), lu bisa nyuntik perintah lu sendiri ke situ, dan root yang jalanin

### tugas
1. bikin tipe `CronCheck` yang implement interface `Check`
2. `Run()`-nya: cek beberapa path cron standar, untuk tiap path, cek permission-nya apakah writable oleh "other" (bit terakhir di permission, misal `rw-rw-rw-` atau `644` vs `666`)
3. laporin sebagai `Finding` kalau ketemu yang writable

### cek pemahaman
1. permission file linux itu 3 kelompok: owner, group, other. bit mana yang paling relevan buat tool lu, dan kenapa "other" lebih berbahaya daripada "owner" dalam konteks ini?
2. gimana cara ngecek bit "writable oleh other" pakai `info.Mode()`, mirip cara lu cek suid tadi?

### checkpoint
tambahin ke `main`: `[]Check{SuidCheck{}, CronCheck{}}`. jalanin, dua check jalan berurutan tanpa saling ganggu.

### commit
```bash
git commit -am "check#2: writable cron detection"
git push
```

---

## tahap 6: check #3 - sudo misconfig

### konsep yang kepake
- `sudo -l` nunjukin apa yang boleh dijalanin user sekarang pakai `sudo`. kalau ada baris `NOPASSWD` atau binary yang ada di gtfobins, itu temuan
- di sini lu butuh **jalanin command eksternal dari dalem go** (`os/exec`), terus **parsing teks output**-nya (bukan baca file lagi kayak check sebelumnya)

### tugas
1. jalanin `sudo -l` dari go (`exec.Command("sudo", "-l").Output()`)
2. parsing output-nya: cari baris yang ada kata `NOPASSWD`, atau binary yang namanya ada di daftar gtfobins yang udah lu bikin
3. laporin sebagai `Finding`

### cek pemahaman
1. kenapa bagian ini butuh unit test paling banyak dibanding check lain? (hint: mikirin input yang "diparsing" datangnya dari mana, dan seberapa bervariasi formatnya)
2. `exec.Command(...).Output()` bisa gagal (misal `sudo` gak ada, atau user gak boleh jalanin `sudo -l` sama sekali). gimana `Run()` lu seharusnya nanganin kegagalan itu, apakah program harus crash atau lanjut ke check lain?

### checkpoint
jalanin di akun lu sendiri, `sudo -l` keluar sesuatu, cocokin manual sama output tool lu.

### commit
```bash
git commit -am "check#3: sudo -l parsing"
git push
```

---

## tahap 7: check #4 - capabilities

### konsep yang kepake
- capabilities itu versi "lebih halus" dari suid: alih-alih binary dapet SEMUA privilege root, dia cuma dikasih sebagian kemampuan spesifik (misal `cap_setuid`, `cap_dac_override`). tapi kalau capability yang dikasih cukup kuat, efeknya mirip suid
- dicek pakai command `getcap -r /` (scan rekursif) atau baca xattr file langsung

### tugas
1. bikin `CapabilityCheck`, jalanin `getcap -r /` lewat `os/exec` (mirip pola di tahap 6)
2. parsing outputnya, cari capability yang berbahaya (`cap_setuid`, `cap_dac_override`, `cap_dac_read_search` minimal)
3. laporin sebagai `Finding`

### cek pemahaman
1. apa bedanya mendasar antara suid dan capability dari sisi "seberapa besar privilege yang dikasih"?
2. kenapa `cap_dac_read_search` dianggep berbahaya padahal namanya kedengeran cuma soal "baca"?

### checkpoint
4 check jalan bareng di `main`, outputnya kebaca dan masuk akal.

### commit
```bash
git commit -am "check#4: capabilities scan"
git push
```

---

## tahap 8: cobra + flag `--json`

### konsep baru
- sampai sini, tool lu dijalanin polos (`go run main.go`), gak ada flag. `cobra` itu library buat bikin cli yang punya flag, subcommand, help text otomatis, dll, standar di tool go

### tugas
1. `go get github.com/spf13/cobra`
2. bikin command root yang nerima flag `--json` (boolean)
3. kalau `--json` dikasih, output `[]Finding` di-marshal pakai `encoding/json` dan diprint sebagai json. kalau nggak, tetep format teks biasa

### cek pemahaman
1. field struct `Finding` lu harus ditambahin json tag (``json:"nama_field"``) biar outputnya rapi. kenapa itu perlu, apa yang terjadi kalau gak dikasih tag?

### checkpoint
```bash
./privesc-enum
./privesc-enum --json | jq
```
dua-duanya ngasih data yang sama, beda format.

### commit
```bash
git commit -am "add cobra, --json flag"
git push
```

**checkpoint besar: 4 check + json. kalau sampai sini kelar sebelum waktu abis, lanjut tahap 9. kalau waktu udah mepet, skip ke tahap 11 (docker lab) dengan 4 check ini aja, itu masih achievement yang solid.**

---

## tahap 9: check #5 - world-writable di path penting

### konsep yang kepake
- mirip tahap 5 (writable cron), tapi lebih umum: file apa pun di path yang "penting" (`/etc`, `/usr/local/bin`, `/usr/lib/systemd/system`) yang bisa ditulis siapa aja itu potensi masalah, karena banyak proses privileged yang baca dari situ

### tugas
- `WorldWritableCheck`, scan beberapa path penting (bukan seluruh filesystem, biar gak kebanjiran hasil), pakai teknik cek permission yang sama kayak tahap 5

### checkpoint & commit
sama pola kayak check sebelumnya.

---

## tahap 10: unit test parser

### konsep baru
- dari semua check, yang paling gampang salah itu **parsing teks** (sudo -l, getcap). unit test di sini artinya: kasih contoh teks yang udah lu tau hasil yang seharusnya, cek fungsi parsing lu ngasih hasil itu, tanpa perlu jalanin `sudo -l` beneran tiap kali test

### tugas
pisahkan logika "parsing teks dari sudo -l / getcap" jadi fungsi sendiri yang nerima `string`, bukan langsung manggil `exec.Command` di dalemnya. ini bikin fungsi itu bisa ditest dengan teks contoh (tanpa perlu akses sistem beneran).

### checkpoint
```bash
go test ./...
```

---

## tahap 11: docker lab

### konsep baru
tool yang cuma dites di laptop sendiri itu belum tool. docker lab = container yang sengaja dikasih misconfig (suid aneh, cron writable, sudo NOPASSWD), jadi lu punya lingkungan konsisten buat mastiin tool lu nangkep semua yang seharusnya

### tugas
1. `Dockerfile` yang nanem 1 misconfig per jenis check
2. build, run, jalanin tool di dalemnya, pastiin semua misconfig yang lu tanam ketangkep

---

## tahap 12: finishing (jangan skip, ini yang dinilai orang)

- readme: masalah yang diselesaikan, cara install, contoh output, perbandingan jujur vs linpeas
- `goreleaser` -> github release, binary linux amd64/arm64
- `LICENSE`, `.gitignore`, github actions (`go test`, `go vet`)
- writeup 1 halaman: apa yang dipelajari, kesulitan, apa yang mau diubah kalau lanjut

---

## aturan main

1. commit tiap selesai satu tahap, jangan numpuk
2. stuck lebih dari ~1-2 jam di satu tahap: tempel kode + error-nya, kita bahas detail
3. **jangan lanjut ke tahap berikutnya kalau belum bisa jawab "cek pemahaman" di tahap sekarang** - itu tandanya masih nebak-nebak, bukan ngerti
4. konsep linux dipelajari pas tahap itu butuh, bukan baca semua teori di depan
5. tes hanya di mesin/lab sendiri

---

## kalau mau ganti ke dangling dns (alternatif)

scope: cli yang terima daftar subdomain, resolve CNAME, deteksi yang nunjuk ke service mati (github pages, s3, heroku, azure, dll), output kandidat takeover. struktur tahapnya sama (prototype -> per-provider check -> lab -> release). datanya bisa dipakai buat metopen dangling dns.
