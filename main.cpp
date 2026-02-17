#include <iostream>
#include <vector>
#include "header.h"

using namespace std;

void show_menu() {
    cout << "============= MENU =============" << endl;
    cout << "1. Modulo Power (AxModP)" << endl;
    cout << "2. Euclid Algorithm" << endl;
    cout << "3. Continued Fraction" << endl;
    cout << "4. Hughes Protocol" << endl;
    cout << "5. MITM Attack" << endl;
    cout << "0. Exit" << endl;
    cout << "Choice > ";
}

int main() {
    setlocale(LC_ALL, "Russian");
    
    while(true) {
        show_menu();
        int choice;
        if (!(cin >> choice)) {
            cin.clear(); 
            cin.ignore(10000, '\n');
            continue;
        }

        if (choice == 0) break;

        if (choice == 1) menu_mod();
        else if (choice == 2) menu_euclid();
        else if (choice == 3) menu_fraction();
        else if (choice == 4) menu_hughes();
        else if (choice == 5) {
            auto keys = make_keys();
            big_int p = get<0>(keys);
            big_int g = get<1>(keys);
            
            // Если атака не удалась с первого раза, пробуем новые ключи
            while (!run_mitm(p, g)) {
                keys = make_keys();
                p = get<0>(keys);
                g = get<1>(keys);
            }
        } 
        else {
            cout << "Incorrect input" << endl;
        }
    }
    return 0;
}