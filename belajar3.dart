
void main() {
  // 1. Operator Aritmatika
  int a = 3;
  int b = 4;

  print('Penjumlahan: ${a + b}');
  print('Pengurangan: ${b - a}');

  // 2. Operator Perbandingan
  int angka1 = 2;
  int angka2 = 5;

  print('Apakah angka1 > angka2? ${angka1 > angka2}');
  print('Apakah angka2 > angka1? ${angka2 > angka1}');

  // 3. Operator Ternary
  int nilai = 80;

  var hasil = (nilai > 75) ? 'Lulus' : 'Tidak Lulus';

  print('Nilai: $nilai');
  print('Status: $hasil');
}
