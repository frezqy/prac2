#include "../header.h"
#include <random>
#include <sstream>

// разложение на множители (нужно для проверки корня)
vector<big_int> get_factors(big_int n) {
    vector<big_int> f;
    if (n % 2 == 0) {
        f.push_back(2);
        while (n % 2 == 0) n /= 2;
    }
    for (big_int i = 3; i * i <= n; i += 2) {
        if (n % i == 0) {
            f.push_back(i);
            while (n % i == 0) n /= i;
        }
    }
    if (n > 2) f.push_back(n);
    return f;
}

// проверка является ли g первообразным корнем
bool is_primitive(big_int g, big_int p) {
    // get_gcd берем из EuclidAlgo.cpp через header.h
    if (get_gcd(g, p) != 1) return false;
    big_int m = p - 1;
    auto facts = get_factors(m);
    for (auto val : facts) {
        // power_mod берем из AxModP.cpp через header.h
        if (power_mod(g, m / val, p) == 1) return false;
    }
    return true;
}

// генератор случайных чисел
big_int get_random(big_int min, big_int max) {
    static mt19937_64 rng(random_device{}());
    uniform_int_distribution<uint64_t> dist;
    big_int val = 0;
    for (int i = 0; i < 4; ++i) val = (val << 64) | dist(rng);
    if (min >= max) return min;
    return min + (val % (max - min));
}

// проверка на сильное простое (p = 2q + 1)
bool is_strong_prime(big_int p) {
    // check_prime берем из AxModP.cpp
    return check_prime(p) && check_prime((p - 1) / 2);
}

// функция создания ключей
tuple<big_int, big_int, big_int, big_int> make_keys() {
    big_int p, g, x, y;
    do { p = get_random(1000, 1000000000); } while (!is_strong_prime(p));
    do { g = get_random(2, p - 2); } while (!is_primitive(g, p));
    x = get_random(2, p - 2);
    do { y = get_random(2, p - 2); } while (get_gcd(y, p - 1) != 1);
    return {p, g, x, y};
}

// заглушка для совместимости 
big_int run_hughes(big_int p, big_int g, big_int x, big_int y) {
    // Реализация внутри меню, здесь просто возврат для линковщика
    return 0; 
}

// локальная криптография для работы с файлами

// локальная степень (чтобы не зависеть от внешних файлов в критичных местах)
big_int h_pow(big_int base, big_int exp, big_int mod) {
    big_int res = 1; base %= mod;
    while (exp > 0) {
        if (exp % 2 == 1) res = (res * base) % mod;
        base = (base * base) % mod; exp /= 2;
    }
    return res;
}

// локальный обратный элемент
big_int h_inv(big_int a, big_int m) {
    big_int m0 = m, t, q;
    big_int x0 = 0, x1 = 1;
    if (m == 1) return 0;
    while (a > 1) {
        if (m == 0) return 0;
        q = a / m; t = m; m = a % m, a = t;
        t = x0; x0 = x1 - q * x0; x1 = t;
    }
    if (x1 < 0) x1 += m0;
    return x1;
}

// гаммирование (шифрование)
void h_crypto(const string& in, string& out, big_int key) {
    out.clear();
    out.resize(in.size());
    big_int gamma = key;
    const big_int mult = 6364136223846793005;
    const big_int inc = 1442695040888963407;

    for (size_t i = 0; i < in.size(); ++i) {
        gamma = gamma * mult + inc;
        char g_byte = static_cast<char>(gamma & 0xFF);
        out[i] = in[i] ^ g_byte;
    }
}

// чтение файла
string h_read(const string& name) {
    ifstream f(name, ios::binary);
    if (!f.is_open()) return "";
    stringstream ss;
    ss << f.rdbuf();
    return ss.str();
}


// основное меню задания


void menu_hughes() {
    cout << "--- [Hughes] Запуск протокола ---" << endl;
    
    // 1. Генерация ключей
    auto keys = make_keys();
    big_int p = get<0>(keys);
    big_int g = get<1>(keys);
    big_int x = get<2>(keys);
    big_int y = get<3>(keys);

    cout << "Параметры сети: p=" << p << ", g=" << g << endl;
    cout << "Секреты: x=" << x << ", y=" << y << endl;

    // 2. Обмен ключами (имитация сети)
    // Алиса -> Бобу: k = g^x
    big_int k_alice_public = h_pow(g, x, p);
    
    // Боб -> Алисе: Y = g^y
    big_int Y_bob_public = h_pow(g, y, p);
    
    // Алиса -> Бобу: X = Y^x
    big_int X_to_bob = h_pow(Y_bob_public, x, p);
    
    // Боб вычисляет общий ключ: K = X^(y^-1)
    big_int z_bob = h_inv(y, p - 1);
    big_int shared_key = h_pow(X_to_bob, z_bob, p);

    cout << "Общий секретный ключ установлен: " << shared_key << endl;

    // 3. Чтение сообщения
    string plain = h_read("hughes_input.txt");
    if (plain.empty()) {
        cout << "Ошибка: файл hughes_input.txt пуст или не найден!" << endl;
        return;
    }
    cout << "Исходное сообщение (" << plain.size() << " байт) прочитано." << endl;

    // 4. Шифрование и Дешифрование
    string cipher, decrypted;
    
    // Алиса шифрует
    h_crypto(plain, cipher, shared_key);
    
    // Боб расшифровывает
    h_crypto(cipher, decrypted, shared_key);

    // 5. Запись в файл
    ofstream fout("hughes_output.txt");
    fout << "=== Результат протокола Хьюза ===" << endl;
    fout << "Общий ключ: " << shared_key << endl;
    fout << "\n[1] ЗАШИФРОВАНО (передано по сети):\n" << cipher << endl;
    fout << "\n[2] РАСШИФРОВАНО (получено Бобом):\n" << decrypted << endl;
    fout.close();

    cout << "Готово! Результат записан в hughes_output.txt" << endl;
}

// реализация xor_crypt для совместимости с header.h (если кто-то вызывает)
void xor_crypt(const string& in, string& out, big_int k) {
    h_crypto(in, out, k);
}