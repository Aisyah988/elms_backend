-- Data demo kecil untuk uji query (bukan seed produksi)
INSERT INTO publishers(name) VALUES ('Penerbit Cipta Pustaka'),('Gramedia Fiktif');
INSERT INTO authors(name) VALUES ('Andi Prasetyo'),('Sari Wulandari'),('Budi Hartono');
INSERT INTO bibliographic_records(title,subtitle,isbn,publication_year,publisher_id,ddc_code,category_id,summary)
SELECT 'Dasar-Dasar Pemrograman Go','Panduan praktis backend','9786021234567',2022,(SELECT id FROM publishers WHERE name='Penerbit Cipta Pustaka'),'000',(SELECT id FROM categories WHERE name='Sains dan Teknologi'),'Pengantar bahasa Go untuk membangun layanan backend.'
UNION ALL SELECT 'Sistem Basis Data Modern',NULL,'9786027654321',2021,(SELECT id FROM publishers WHERE name='Gramedia Fiktif'),'000',(SELECT id FROM categories WHERE name='Sains dan Teknologi'),'Konsep PostgreSQL, indeks, dan transaksi.';
INSERT INTO bibliographic_authors(record_id,author_id,position)
SELECT r.id,a.id,1 FROM bibliographic_records r, authors a WHERE r.title LIKE 'Dasar%' AND a.name='Andi Prasetyo'
UNION ALL SELECT r.id,a.id,1 FROM bibliographic_records r, authors a WHERE r.title LIKE 'Sistem%' AND a.name='Sari Wulandari';
INSERT INTO book_copies(record_id,barcode,home_branch_id,current_branch_id,shelf_location,price)
SELECT x.id,'ELMS-'||lpad((row_number() OVER (ORDER BY x.id, x.n))::text,6,'0'),b.id,b.id,'000-A'||x.n,95000
FROM (SELECT r.id, n FROM bibliographic_records r CROSS JOIN generate_series(1,2) n) x
JOIN branches b ON b.code='PST';
