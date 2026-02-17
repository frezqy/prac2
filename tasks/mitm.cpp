#include "../header.h"
#include <string>
#include <vector>
#include <sstream>
#include <random>

using namespace std;

// возведение в степень по модулю
big_int mitm_pow(big_int base, big_int exp, big_int mod) {
    big_int res = 1;
    base %= mod;
    while (exp > 0) {
        if (exp % 2 == 1) res = (res * base) % mod;
        base = (base * base) % mod;
        exp /= 2;
    }
    return res;
}

// поиск обратного элемента (расширенный евклид)
big_int mitm_inv(big_int a, big_int m) {
    big_int m0 = m, t, q;
    big_int x0 = 0, x1 = 1;
    if (m == 1) return 0;
    while (a > 1) {
        if (m == 0) return 0;
        q = a / m;
        t = m; m = a % m, a = t;
        t = x0; x0 = x1 - q * x0; x1 = t;
    }
    if (x1 < 0) x1 += m0;
    return x1;
}

// генерация случайных чисел (64 бит -> 128 бит)
big_int mitm_rand(big_int min, big_int max) {
    static mt19937_64 rng(random_device{}());
    uniform_int_distribution<uint64_t> dist;
    big_int val = 0;
    // склеиваем 4 блока по 64 бита для получения 256-битного числа (запас для int128_t)
    for (int i = 0; i < 4; ++i) val = (val << 64) | dist(rng);
    if (min >= max) return min;
    return min + (val % (max - min));
}

// нод
big_int mitm_gcd(big_int a, big_int b) {
    while (b) { a %= b; swap(a, b); } return a;
}

// алгоритм шифрования (xor гаммирование)
// используем ключ как генератор псевдослучайной последовательности
void crypto_process(const string& input, string& output, big_int key) {
    output.clear();
    output.resize(input.size());
    
    // генератор гаммы на основе ключа
    big_int gamma = key;
    const big_int multiplier = 6364136223846793005;
    const big_int increment = 1442695040888963407;

    for (size_t i = 0; i < input.size(); ++i) {
        // линейный конгруэнтный метод для генерации байта гаммы
        gamma = gamma * multiplier + increment;
        char gamma_byte = static_cast<char>(gamma & 0xFF);
        output[i] = input[i] ^ gamma_byte;
    }
}

// чтение файла в строку
string read_file(const string& filename) {
    ifstream f(filename, ios::binary);
    if (!f.is_open()) return "";
    stringstream buffer;
    buffer << f.rdbuf();
    return buffer.str();
}

// логика атаки

bool run_mitm(big_int p, big_int g) {
    cout << "\n--- [mitm] инициализация атаки ---" << endl;
    
    // 1. чтение исходного сообщения алисы
    string alice_msg = read_file("mitm_input.txt");
    if (alice_msg.empty()) {
        cout << "ошибка: файл mitm_input.txt пуст или не найден!" << endl;
        return false;
    }
    cout << "сообщение алисы загружено (" << alice_msg.size() << " байт)" << endl;

    // 2. генерация участников
    big_int x_alice = mitm_rand(2, p - 2);
    
    big_int y_bob;
    do { y_bob = mitm_rand(2, p - 2); } while (mitm_gcd(y_bob, p - 1) != 1);

    big_int x_eva = mitm_rand(2, p - 2); 
    big_int y_eva; 
    do { y_eva = mitm_rand(2, p - 2); } while (mitm_gcd(y_eva, p - 1) != 1);

    // 3. вычисление ключей
    // ева дает алисе свой ключ, притворяясь бобом
    big_int Y_fake_for_alice = mitm_pow(g, y_eva, p);
    
    // алиса отправляет зашифрованное на X_A (ключ алиса-ева)
    big_int X_sent_by_alice = mitm_pow(Y_fake_for_alice, x_alice, p);
    
    // ева вычисляет общий секрет с алисой
    big_int z_eva = mitm_inv(y_eva, p - 1);
    big_int shared_secret_AE = mitm_pow(X_sent_by_alice, z_eva, p);
    
    // ева готовит ключ для боба
    big_int Y_bob_real = mitm_pow(g, y_bob, p);
    big_int X_fake_for_bob = mitm_pow(Y_bob_real, x_eva, p);
    
    // боб вычисляет секрет с евой
    big_int z_bob = mitm_inv(y_bob, p - 1);
    big_int shared_secret_EB = mitm_pow(X_fake_for_bob, z_bob, p);
    
    cout << "ключи установлены:" << endl;
    cout << "  алиса <-> ева: " << shared_secret_AE << endl;
    cout << "  ева <-> боб:   " << shared_secret_EB << endl;
    
    // 4. перехват и запись лога
    ofstream log("mitm_output.txt");
    log << "=== отчет о перехвате ===" << endl;
    
    // алиса шифрует
    string cipher_alice;
    crypto_process(alice_msg, cipher_alice, shared_secret_AE);
    log << "[1] алиса отправила (шифротекст):\n" << cipher_alice << "\n" << endl;
    
    // ева расшифровывает
    string decrypted_by_eva;
    crypto_process(cipher_alice, decrypted_by_eva, shared_secret_AE);
    log << "[2] ева расшифровала (чистый текст):\n" << decrypted_by_eva << "\n" << endl;
    
    cout << "\n[!] сообщение перехвачено!" << endl;
    cout << "текст алисы: " << decrypted_by_eva << endl;
    
    // подмена
    cout << "\nвведите поддельное сообщение для боба (или enter для стандартной подмены): ";
    string fake_msg;
    cin.ignore(); 
    getline(cin, fake_msg);
    
    if (fake_msg.empty()) {
        fake_msg = "внимание! ваш аккаунт взломан, переведите средства на счет евы.";
    }
    
    log << "[3] ева подменила на:\n" << fake_msg << "\n" << endl;
    
    // ева шифрует для боба
    string cipher_fake;
    crypto_process(fake_msg, cipher_fake, shared_secret_EB);
    log << "[4] ева отправила бобу (шифротекст подделки):\n" << cipher_fake << "\n" << endl;
    
    // боб расшифровывает
    string received_by_bob;
    crypto_process(cipher_fake, received_by_bob, shared_secret_EB);
    log << "[5] боб прочитал:\n" << received_by_bob << endl;
    
    cout << "атака завершена. подробный лог записан в mitm_output.txt" << endl;
    log.close();
    
    return true;
}