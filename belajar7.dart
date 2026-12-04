
void main() {
  // 1. CLASS, OBJECT, PROPERTY, CONSTRUCTOR, METHOD
  print('=== CLASS DAN OBJECT ===');

  var person1 = Person('Alice', 25);
  person1.greet();

  // 2. CONSTRUCTOR BIASA
  print('\n=== CONSTRUCTOR ===');

  var car1 = Car('Toyota', 'Avanza');
  print('Mobil: ${car1.brand} ${car1.model}');

  // 3. NAMED CONSTRUCTOR
  print('\n=== NAMED CONSTRUCTOR ===');

  var tesla = Car.electric('Model 3');
  print('Mobil: ${tesla.brand} ${tesla.model}');

  // 4. INITIALIZER LIST
  print('\n=== INITIALIZER LIST ===');

  var point = Point(10, 20);

  // 5. INHERITANCE (PEWARISAN)
  print('\n=== INHERITANCE ===');

  var cat = Cat();
  cat.eat();
  cat.meow();

  // 6. OVERRIDING DAN SUPER
  print('\n=== METHOD OVERRIDING ===');

  var dog = Dog();
  dog.eat();

  // 7. MIXIN
  print('\n=== MIXIN ===');

  var bird = Bird();
  bird.fly();

  // 8. ENCAPSULATION DAN GETTER
  print('\n=== ENCAPSULATION ===');

  var account = BankAccount('1234567890');
  print('Nomor rekening: ${account.accountNumber}');

  // 9. POLYMORPHISM
  print('\n=== POLYMORPHISM ===');

  Animal animal1 = Animal();
  Animal animal2 = Dog();

  animal1.makeSound();
  animal2.makeSound();

  // 10. ABSTRACT CLASS
  print('\n=== ABSTRACT CLASS ===');

  var circle = Circle();
  circle.draw();

  // 11. INTERFACE (IMPLEMENTS)
  print('\n=== INTERFACE ===');

  var airplane = Airplane();
  airplane.fly();
}

// CLASS DAN OBJECT
class Person {
  String name;
  int age;

  Person(this.name, this.age);

  void greet() {
    print('Halo, nama saya $name, usia $age tahun.');
  }
}

// CONSTRUCTOR BIASA DAN NAMED CONSTRUCTOR
class Car {
  String brand;
  String model;

  Car(this.brand, this.model);

  Car.electric(String model)
      : brand = 'Tesla',
        model = model;
}

// INITIALIZER LIST
class Point {
  final int x;
  final int y;

  Point(int x, int y)
      : x = x,
        y = y {
    print('Point created at ($x, $y)');
  }
}

// INHERITANCE (PEWARISAN)
class Animal {
  void eat() {
    print('Makan...');
  }

  void makeSound() {
    print('Suara hewan...');
  }
}

class Cat extends Animal {
  void meow() {
    print('Meow!');
  }
}

// OVERRIDING DAN SUPER
class Dog extends Animal {
  @override
  void eat() {
    super.eat();
    print('Dog is eating...');
  }

  @override
  void makeSound() {
    print('Guk guk!');
  }
}

// MIXIN
mixin Flyable {
  void fly() {
    print('Terbang...');
  }
}

class Bird with Flyable {}

// ENCAPSULATION DAN GETTER
class BankAccount {
  String _accountNumber;

  BankAccount(this._accountNumber);

  String get accountNumber {
    return '****${_accountNumber.substring(4)}';
  }
}

// ABSTRACT CLASS
abstract class Shape {
  void draw();
}

class Circle extends Shape {
  @override
  void draw() {
    print('Menggambar lingkaran...');
  }
}

// INTERFACE
class FlyableInterface {
  void fly() {
    print('Terbang...');
  }
}

class Airplane implements FlyableInterface {
  @override
  void fly() {
    print('Pesawat terbang...');
  }
}
