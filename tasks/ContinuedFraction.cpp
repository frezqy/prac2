#include "../header.h"

// разложение в цепную дробь
vector<big_int> calc_fraction(big_int a, big_int b) {
    vector<big_int> list;
    // алгоритм похож на евклида
    while (b != 0) {
        list.push_back(a / b); // записываем целую часть
        big_int rem = a % b; // остаток
        a = b;
        b = rem; // сдвигаем
    }
    return list;
}

// решение диофантова уравнения ax + by = c
void solve_diophantine(big_int a, big_int b, big_int c) {
    // ищем нод и коэффициенты
    auto res = gcd_extended(a, b);
    big_int gcd_val = res[0];
    big_int x = res[1];
    big_int y = res[2];

    // если с не делится на нод, решений нет
    if (c % gcd_val != 0) {
        cout << "нет решений в целых числах" << endl;
        return;
    }
    
    // масштабируем решение
    big_int mult = c / gcd_val;
    x *= mult;
    y *= mult;

    cout << "частное решение: x=" << x << ", y=" << y << endl;
    // выводим формулу общего решения
    cout << "общее: x = " << x << " + " << b/gcd_val << "*k" << endl;
    cout << "       y = " << y << " - " << a/gcd_val << "*k" << endl;
}

void menu_fraction() {
    cout << "уравнение варианта: 439a + 118b = 3" << endl;
    // вычисляем дробь
    auto fr = calc_fraction(439, 118);
    cout << "цепная дробь: ";
    for (auto val : fr) cout << val << " ";
    cout << endl;
    // решаем уравнение
    solve_diophantine(439, 118, 3);
}