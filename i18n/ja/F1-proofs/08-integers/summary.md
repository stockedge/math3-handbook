---
title: 概要
---

- 整数 $\mathbb{Z}$ は、整数の原則に従って、算術規則 (@def:integers) と順序規則 (@def:int-order) に従います。これらのルールから、$a \cdot 0 = 0$、$(-a)(-b) = ab$、非ゼロ因数のキャンセル、および不等式のルールに従います。
- 整数 $a$ は、整数 $k$ (@def:divides) の $b = ak$ の場合、$b$ を除算します ($a \mid b$ と書きます)。 $b$ と $c$ の公約数は、各整数の組み合わせ $bx + cy$ (@prop:divides-rules) を除算します。
- $b > 0$ の場合、各整数 $a$ は、一意の $q$ および $0 \leq r < b$ (@thm:division-algorithm) を持つ $a = qb + r$ です。整然とした原理が存在を証明し、$r$ の境界が独自性を与えます。
- $a$ と $b$ の gcd は、それらの最大公約数 (@def:gcd) です。 $\gcd(a, b) = \gcd(b, a \bmod b)$ (@lem:gcd-step) なので、Euclid のアルゴリズムでそれが見つかり (@thm:euclid-algorithm)、2 つのラウンドで数値が半分になります (@prop:div-euclid-halving)。
- ベズーの恒等式: 整数 $x$ および $y$ と $ax + by = \gcd(a, b)$ があり、gcd は最小の正の整数の組み合わせ (@thm:bezout) です。拡張アルゴリズムは、$x$ および $y$ (@alg:extended-euclid) を見つけます。
- 方程式 $ax + by = c$ は、$\gcd(a, b) \mid c$ (@prop:div-linear-solvable) の場合にのみ整数解を持ちます。
- 共素整数には gcd 1 (@def:coprime) があります。 $a \mid bc$ と $\gcd(a, b) = 1$ の場合は、$a \mid c$ (@lem:div-coprime-divides)。
- 各公倍数は lcm (@prop:div-lcm-divides) の倍数、$a, b > 0$ (@prop:gcd-times-lcm) の場合は $\gcd(a, b) \operatorname{lcm}(a, b) = ab$ です。
- 基本 $b \geq 2$ の場合、各 $n \geq 1$ には、基本表現 $n = (d_k \dots d_0)_b$ (@prop:base-representation-unique) が 1 つだけあります。割り算を繰り返すと右から数字が求められ、ホーナーの法則によって数字が数値に変換されます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathbb{Z}$ |整数のセット | @sec:integer-rules |
| $a \mid b$ | $a$ は $b$ を割ります | |
| $a \nmid b$ | $a$ は $b$ を除算しません | |
| $a \bmod b$ | $a$ を $b$ で割った余り | |
| $\gcd(a, b)$ | $a$ と $b$ の最大公約数 | |
| $\operatorname{lcm}(a, b)$ | $a$ と $b$ の最小公倍数 | |
| $(d_k \dots d_0)_b$ |基数 $b$ に $d_k, \dots, d_0$ の数字を含む数値 | |
