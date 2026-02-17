#pragma once
#include <vector>
#include <string>
#include <fstream>
#include <tuple>
#include <iostream>
#include <boost/multiprecision/cpp_int.hpp>
#include <boost/random.hpp>

using namespace std;
namespace mp = boost::multiprecision;

// единый тип данных для всех файлов
typedef mp::int128_t big_int;

// функции для задания 1 (AxModP)
bool check_prime(big_int n);
string to_bin(big_int n);
bool check_fermat(big_int pow, big_int mod);
big_int power_mod(big_int base, big_int exp, const big_int& mod);
big_int power_mod_fast(big_int base, big_int exp, big_int mod);
void menu_mod();

// функции для задания 2 (Euclid) 
big_int get_gcd(big_int a, big_int b);
vector<big_int> gcd_extended(big_int a, big_int b);
bool is_coprime(big_int val);
void menu_euclid();

// функции для задания 3 (Fraction)
vector<big_int> calc_fraction(big_int a, big_int b);
void solve_diophantine(big_int a, big_int b, big_int c);
void menu_fraction();

// функции для задания 4 (Hughes)
vector<big_int> get_factors(big_int n);
bool is_primitive(big_int g, big_int p);
big_int get_random(big_int min, big_int max);
bool is_strong_prime(big_int p);
tuple<big_int, big_int, big_int, big_int> make_keys();
big_int run_hughes(big_int p, big_int g, big_int x, big_int y);
void xor_crypt(const string& in, string& out, big_int k);
void menu_hughes();

// функции для задания 5 (MITM)
bool run_mitm(big_int p, big_int g);