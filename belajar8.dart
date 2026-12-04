
import 'dart:async';

void main() async {
  // 1. FUTURE, ASYNC, DAN AWAIT
  print('=== FUTURE, ASYNC, AWAIT ===');

  await getData();

  // 2. THEN DAN CATCHERROR
  print('\n=== THEN DAN CATCHERROR ===');

  await getDataThen();

  // 3. STREAM DENGAN LISTEN
  print('\n=== STREAM DENGAN LISTEN ===');

  countNumbers(5).listen((number) {
    print('Angka: $number');
  });

  // 4. STREAM DENGAN AWAIT FOR
  print('\n=== STREAM DENGAN AWAIT FOR ===');

  await for (int number in countNumbers(3)) {
    print('Angka: $number');
  }

  print('\nProgram selesai.');
}

// Fungsi Future
Future<String> fetchData() async {
  await Future.delayed(Duration(seconds: 2));
  return 'Data berhasil diambil!';
}

// Fungsi Async dan Await
Future<void> getData() async {
  print('Memulai pengambilan data...');

  String data = await fetchData();

  print(data);
}

// Fungsi Then dan CatchError
Future<void> getDataThen() async {
  print('Memulai pengambilan data...');

  await fetchData()
      .then((data) {
        print(data);
      })
      .catchError((e) {
        print('Terjadi error: $e');
      });
}

// Fungsi Stream
Stream<int> countNumbers(int max) async* {
  for (int i = 1; i <= max; i++) {
    await Future.delayed(Duration(seconds: 1));

    yield i;
  }
}
