CREATE DATABASE IF NOT EXISTS db_kuesioner_nafis
  CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE db_kuesioner_nafis;

CREATE TABLE IF NOT EXISTS respondents (
  id            INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama          VARCHAR(150) NOT NULL,
  nim           VARCHAR(30)  NOT NULL,
  jurusan       VARCHAR(120) NOT NULL,
  fakultas      VARCHAR(80)  NOT NULL,
  angkatan      SMALLINT     NULL,
  jenis_kelamin ENUM('Laki-laki','Perempuan') NULL,
  jenjang       ENUM('Sarjana (S1)','Magister (S2)','Doktor (S3)') NULL,
  frekuensi     ENUM('Setiap hari','2-3 kali per minggu','Sekali per minggu','Sesekali') NULL,
  lama_pakai    ENUM('Lebih dari 2 tahun','1-2 tahun','Kurang dari 1 tahun') NULL,
  consent       TINYINT(1) NOT NULL DEFAULT 1,
  submitted_at  DATETIME   NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ip_hash       CHAR(64)   NULL,
  UNIQUE KEY uq_nim (nim)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS items (
  code      VARCHAR(5)  PRIMARY KEY,
  construct VARCHAR(5)  NOT NULL,
  statement TEXT        NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS answers (
  respondent_id INT UNSIGNED NOT NULL,
  item_code     VARCHAR(5)   NOT NULL,
  value         TINYINT UNSIGNED NOT NULL,
  PRIMARY KEY (respondent_id, item_code),
  CONSTRAINT chk_value CHECK (value BETWEEN 1 AND 7),
  FOREIGN KEY (respondent_id) REFERENCES respondents(id) ON DELETE CASCADE,
  FOREIGN KEY (item_code)     REFERENCES items(code)
) ENGINE=InnoDB;

INSERT IGNORE INTO items (code, construct, statement) VALUES
('SQ1', 'SQ', 'Digilib UNDIP mudah diakses kapan saja saya membutuhkannya.'),
('SQ2', 'SQ', 'Fitur-fitur Digilib UNDIP berfungsi dengan baik dan andal.'),
('SQ3', 'SQ', 'Tampilan Digilib UNDIP jelas dan nyaman digunakan.'),
('SQ4', 'SQ', 'Digilib UNDIP merespons dengan cepat saat saya mencari atau mengunduh materi.'),
('IQ1', 'IQ', 'Informasi di Digilib UNDIP akurat dan dapat diandalkan.'),
('IQ2', 'IQ', 'Materi di Digilib UNDIP relevan dengan kebutuhan akademik saya.'),
('IQ3', 'IQ', 'Informasi di Digilib UNDIP lengkap dan memadai.'),
('IQ4', 'IQ', 'Informasi di Digilib UNDIP mudah dipahami.'),
('PA1', 'PA', 'Digilib UNDIP memungkinkan saya menemukan sumber akademik yang saya butuhkan.'),
('PA2', 'PA', 'Digilib UNDIP mendukung saya untuk mengunduh dan memanfaatkan materi dengan mudah.'),
('PA3', 'PA', 'Digilib UNDIP memberi kesempatan untuk mengeksplorasi koleksi sesuai minat penelitian saya.'),
('PE1', 'PE', 'Menggunakan Digilib UNDIP membantu saya menyelesaikan tugas akademik lebih efektif.'),
('PE2', 'PE', 'Digilib UNDIP meningkatkan produktivitas belajar atau penelitian saya.'),
('PE3', 'PE', 'Digilib UNDIP bermanfaat untuk mencapai tujuan akademik saya.'),
('EE1', 'EE', 'Saya mudah mempelajari cara menggunakan Digilib UNDIP.'),
('EE2', 'EE', 'Interaksi saya dengan Digilib UNDIP jelas dan tidak membingungkan.'),
('EE3', 'EE', 'Saya merasa mahir menggunakan Digilib UNDIP.'),
('US1', 'US', 'Saya puas dengan pengalaman menggunakan Digilib UNDIP.'),
('US2', 'US', 'Digilib UNDIP memenuhi harapan saya sebagai layanan perpustakaan digital.'),
('US3', 'US', 'Secara keseluruhan, saya senang menggunakan Digilib UNDIP.'),
('CI1', 'CI', 'Saya berniat terus menggunakan Digilib UNDIP di masa mendatang.'),
('CI2', 'CI', 'Saya akan menggunakan Digilib UNDIP secara rutin untuk keperluan akademik.'),
('CI3', 'CI', 'Saya lebih memilih Digilib UNDIP dibanding alternatif serupa untuk kebutuhan akademik.'),
('AU1', 'AU', 'Saya sering menggunakan Digilib UNDIP untuk mencari referensi.'),
('AU2', 'AU', 'Saya memanfaatkan Digilib UNDIP dalam pengerjaan tugas atau penelitian.'),
('AU3', 'AU', 'Saya secara aktif mengakses Digilib UNDIP ketika membutuhkan sumber akademik.'),
('SB1', 'SB', 'Digilib UNDIP membantu meningkatkan kualitas karya akademik saya.'),
('SB2', 'SB', 'Penggunaan Digilib UNDIP mendukung pencapaian hasil belajar atau penelitian yang lebih baik.'),
('SB3', 'SB', 'Digilib UNDIP berkontribusi pada manfaat akademik yang saya rasakan sebagai mahasiswa.');

CREATE OR REPLACE VIEW v_export_wide AS
SELECT
  r.id,
  r.nim,
  r.nama,
  r.jurusan,
  r.fakultas,
  r.angkatan,
  r.jenis_kelamin,
  r.jenjang,
  r.frekuensi,
  r.lama_pakai,
  r.submitted_at,
  MAX(CASE WHEN a.item_code = 'SQ1' THEN a.value END) AS SQ1,
  MAX(CASE WHEN a.item_code = 'SQ2' THEN a.value END) AS SQ2,
  MAX(CASE WHEN a.item_code = 'SQ3' THEN a.value END) AS SQ3,
  MAX(CASE WHEN a.item_code = 'SQ4' THEN a.value END) AS SQ4,
  MAX(CASE WHEN a.item_code = 'IQ1' THEN a.value END) AS IQ1,
  MAX(CASE WHEN a.item_code = 'IQ2' THEN a.value END) AS IQ2,
  MAX(CASE WHEN a.item_code = 'IQ3' THEN a.value END) AS IQ3,
  MAX(CASE WHEN a.item_code = 'IQ4' THEN a.value END) AS IQ4,
  MAX(CASE WHEN a.item_code = 'PA1' THEN a.value END) AS PA1,
  MAX(CASE WHEN a.item_code = 'PA2' THEN a.value END) AS PA2,
  MAX(CASE WHEN a.item_code = 'PA3' THEN a.value END) AS PA3,
  MAX(CASE WHEN a.item_code = 'PE1' THEN a.value END) AS PE1,
  MAX(CASE WHEN a.item_code = 'PE2' THEN a.value END) AS PE2,
  MAX(CASE WHEN a.item_code = 'PE3' THEN a.value END) AS PE3,
  MAX(CASE WHEN a.item_code = 'EE1' THEN a.value END) AS EE1,
  MAX(CASE WHEN a.item_code = 'EE2' THEN a.value END) AS EE2,
  MAX(CASE WHEN a.item_code = 'EE3' THEN a.value END) AS EE3,
  MAX(CASE WHEN a.item_code = 'US1' THEN a.value END) AS US1,
  MAX(CASE WHEN a.item_code = 'US2' THEN a.value END) AS US2,
  MAX(CASE WHEN a.item_code = 'US3' THEN a.value END) AS US3,
  MAX(CASE WHEN a.item_code = 'CI1' THEN a.value END) AS CI1,
  MAX(CASE WHEN a.item_code = 'CI2' THEN a.value END) AS CI2,
  MAX(CASE WHEN a.item_code = 'CI3' THEN a.value END) AS CI3,
  MAX(CASE WHEN a.item_code = 'AU1' THEN a.value END) AS AU1,
  MAX(CASE WHEN a.item_code = 'AU2' THEN a.value END) AS AU2,
  MAX(CASE WHEN a.item_code = 'AU3' THEN a.value END) AS AU3,
  MAX(CASE WHEN a.item_code = 'SB1' THEN a.value END) AS SB1,
  MAX(CASE WHEN a.item_code = 'SB2' THEN a.value END) AS SB2,
  MAX(CASE WHEN a.item_code = 'SB3' THEN a.value END) AS SB3
FROM respondents r
JOIN answers a ON a.respondent_id = r.id
GROUP BY
  r.id, r.nim, r.nama, r.jurusan, r.fakultas, r.angkatan,
  r.jenis_kelamin, r.jenjang, r.frekuensi, r.lama_pakai, r.submitted_at;
