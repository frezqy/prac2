#include "../header.h"

// проверка числа на простоту перебором
bool check_prime(big_int n) {
    // 0 и 1 не простые
    if (n <= 1) return false;
    // 2 и 3 простые
    if (n == 2 || n == 3) return true;
    // исключаем четные и кратные 3
    if (n % 2 == 0 || n % 3 == 0) return false;
    // идем с шагом 6 для скорости (оптимизация)
    for (big_int i = 5; i * i <= n; i += 6) {
        // проверяем делимость на i и i+2
        if (n % i == 0 || n % (i + 2) == 0) return false;
    }
    return true;
}

// перевод числа в двоичную строку (нужно для быстрого возведения)
string to_bin(big_int n) {
    if (n == 0) return "0";
    string res = "";
    while (n > 0) {
        // берем остаток от деления на 2 и пишем в начало строки
        res.insert(0, to_string(static_cast<int>(n % 2)));
        // сдвигаем число вправо (делим на 2)
        n >>= 1;
    }
    return res;
}

// малая теорема ферма: a^(p-1) = 1 mod p
bool check_fermat(big_int exp, big_int mod) {
    // модуль должен быть простым
    if (!check_prime(mod)) return false;
    // если степень равна p-1, условие выполнено
    return (exp == mod - 1);
}

// обычное возведение в степень (медленное, но надежное)
big_int power_mod(big_int base, big_int exp, const big_int& mod) {
    // проверка модуля на простоту
    if (!check_prime(mod)) {
        cout << "ошибка: модуль должен быть простым" << endl;
        exit(1);
    }
    // если число делится на модуль, остаток 0
    if (base % mod == 0) return 0;
    // если степень равна p-1, сразу возвращаем 1 (ферма)
    if (check_fermat(exp, mod)) return 1;

    big_int res = 1;
    base %= mod;
    // цикл пока степень не станет 0
    while (exp > 0) {
        // если степень нечетная, умножаем результат на основание
        if (exp % 2 == 1) res = (res * base) % mod;
        // возводим основание в квадрат
        base = (base * base) % mod;
        // делим степень на 2
        exp /= 2;
    }
    return res;
}

// быстрое возведение через двоичную запись степени
big_int power_mod_fast(big_int base, big_int exp, big_int mod) {
    if (!check_prime(mod)) exit(1);
    big_int y = 1;
    big_int s = base % mod;
    // переводим степень в биты (например 13 -> 1101)
    string bin_str = to_bin(exp);
    
    // идем от младших битов к старшим (с конца строки)
    for (int i = bin_str.length() - 1; i >= 0; i--) {
        // если бит равен 1, домножаем результат
        if (bin_str[i] == '1') y = (y * s) % mod;
        // на каждом шаге возводим буфер в квадрат
        s = (s * s) % mod;
    }
    return y;
}

// меню для первого задания
void menu_mod() {
    big_int a, x, p;
    cout << "введите a, степень x и модуль p: ";
    // защита от ввода букв
    while (!(cin >> a >> x >> p)) {
        cin.clear(); cin.ignore(10000, '\n');
    }
    cout << "обычный метод: " << power_mod(a, x, p) << endl;
    cout << "быстрый метод: " << power_mod_fast(a, x, p) << endl;
}