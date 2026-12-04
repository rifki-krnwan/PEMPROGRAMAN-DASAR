
void main() {
  // 1. Fungsi dengan nilai kembalian
  int hasilPenjumlahan = tambah(2, 3);
  print('Hasil Penjumlahan: $hasilPenjumlahan');

  // 2. Fungsi tanpa nilai kembalian (void)
  cetakHello();

  // 3. Fungsi dengan parameter fungsi
  var hasilPerkalian = hitung(4, 5, (a, b) => a * b);
  print('Hasil Perkalian: $hasilPerkalian');

  // 4. Fungsi Anonim
  var salam = () {
    print('Halo Dunia!');
  };
  salam();

  // 5. Fungsi Arrow
  print('Hasil Kali: ${kali(3, 4)}');

  // 6. Fungsi Rekursif (Faktorial)
  print('Faktorial 5: ${faktorial(5)}');

  // 7. Fungsi dengan Optional Parameter
  sapa('Faisal');
  sapa('Faisal', 'Selamat pagi');

  // 8. Fungsi dengan Named Parameter
  tampilkanProfil(nama: 'Faisal', umur: 20);

  // 9. Fungsi Sapaan
  sapaNama('Faisal');

  // 10. Program Utama
  print('Program dimulai di sini.');
}

// Fungsi dengan nilai kembalian
int tambah(int a, int b) {
  return a + b;
}

// Fungsi tanpa nilai kembalian
void cetakHello() {
  print('Hello World');
}

// Fungsi dengan parameter fungsi
int hitung(int x, int y, int Function(int, int) operasi) {
  return operasi(x, y);
}

// Fungsi Arrow
int kali(int a, int b) => a * b;

// Fungsi Rekursif
int faktorial(int n) {
  if (n <= 1) return 1;
  return n * faktorial(n - 1);
}

// Fungsi dengan Optional Parameter
void sapa(String nama, [String? sapaan]) {
  print('Halo, ${sapaan ?? 'teman'} $nama!');
}

// Fungsi dengan Named Parameter
void tampilkanProfil({
  required String nama,
  int umur = 0,
}) {
  print('Nama: $nama, Umur: $umur');
}

// Fungsi Sapaan
void sapaNama(String nama) {
  print('Halo, $nama!');
}
