
void main() {
  // 1. LIST
  print('=== LIST ===');

  List<int> numbers = [1, 2, 3, 4];
  var names = ['Alice', 'Bob', 'Charlie'];
  List<dynamic> mixed = [1, 'Dart', true];

  print('Numbers: $numbers');
  print('Names: $names');
  print('Mixed: $mixed');

  // Mengakses List
  print('Nama pertama: ${names[0]}');

  // Menambah data
  names.add('Diana');
  names.insert(1, 'Eve');
  print('Setelah ditambah: $names');

  // Menghapus data
  names.remove('Bob');
  names.removeAt(0);
  print('Setelah dihapus: $names');

  // 2. COLLECTION IF
  print('\n=== COLLECTION IF ===');

  bool isAdmin = true;

  var menuItems = [
    'Home',
    'Profile',
    if (isAdmin) 'Admin Panel',
  ];

  print('Menu: $menuItems');

  // 3. COLLECTION FOR
  print('\n=== COLLECTION FOR ===');

  var squares = [for (var n in numbers) n * n];

  print('Angka: $numbers');
  print('Hasil kuadrat: $squares');

  // 4. SPREAD OPERATOR
  print('\n=== SPREAD OPERATOR ===');

  var newList = [...numbers, 5, 6];

  print('List baru: $newList');

  // 5. MAP
  print('\n=== MAP ===');

  Map<String, int> ages = {
    'Alice': 25,
    'Bob': 30,
    'Charlie': 22,
  };

  var person = {
    'name': 'Diana',
    'age': 28,
    'isStudent': false,
  };

  print('Data usia: $ages');
  print('Data orang: $person');

  // Mengakses Map
  print('Usia Alice: ${ages['Alice']}');

  // Menambah dan mengubah data
  ages['Diana'] = 28;
  ages['Bob'] = 31;

  print('Setelah diperbarui: $ages');

  // Menghapus data
  ages.remove('Charlie');

  print('Setelah dihapus: $ages');

  // Memeriksa isi Map
  print('Ada Alice? ${ages.containsKey('Alice')}');
  print('Ada nilai 30? ${ages.containsValue(30)}');

  // 6. SET
  print('\n=== SET ===');

  Set<String> fruits = {
    'Apple',
    'Banana',
    'Orange',
  };

  var uniqueNumbers = {1, 2, 3, 3, 4};

  print('Buah: $fruits');
  print('Angka unik: $uniqueNumbers');

  // Menambah dan menghapus Set
  fruits.add('Mango');
  fruits.remove('Apple');

  print('Setelah diperbarui: $fruits');

  // 7. OPERASI SET
  print('\n=== OPERASI SET ===');

  var setA = {1, 2, 3};
  var setB = {3, 4, 5};

  print('Set A: $setA');
  print('Set B: $setB');

  // Union (Gabungan)
  print('Union: ${setA.union(setB)}');

  // Intersection (Irisan)
  print('Intersection: ${setA.intersection(setB)}');
}
