
void main() {
  // 1. Percabangan IF, ELSE IF, ELSE
  int umur = 17;

  print('=== Percabangan IF ===');
  if (umur >= 18) {
    print('Sudah dewasa');
  } else if (umur >= 13) {
    print('Remaja');
  } else {
    print('Anak-anak');
  }

  // 2. Percabangan SWITCH
  int hari = 3;

  print('\n=== Percabangan SWITCH ===');
  switch (hari) {
    case 1:
      print('Senin');
      break;
    case 2:
      print('Selasa');
      break;
    case 3:
      print('Rabu');
      break;
    case 4:
      print('Kamis');
      break;
    case 5:
      print('Jumat');
      break;
    default:
      print('Akhir pekan!');
      break;
  }

  // 3. Perulangan FOR
  print('\n=== Perulangan FOR ===');
  for (int i = 1; i <= 5; i++) {
    print(i);
  }

  // 4. Perulangan WHILE
  print('\n=== Perulangan WHILE ===');
  int angka = 1;
  while (angka <= 5) {
    print(angka);
    angka++;
  }

  // 5. Perulangan DO WHILE
  print('\n=== Perulangan DO WHILE ===');
  int nomor = 1;
  do {
    print(nomor);
    nomor++;
  } while (nomor <= 5);

  // 6. LIST dan FOR IN
  print('\n=== LIST BUAH ===');
  List<String> buah = ['apel', 'pisang', 'jeruk'];

  for (var b in buah) {
    print(b);
  }
}
