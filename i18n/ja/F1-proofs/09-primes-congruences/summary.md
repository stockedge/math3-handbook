---
title: 概要
---

- 素数は、正の約数が 1 と $p$ (@def:prime) のみである自然数 $p \geq 2$ です。エラトステネスのふるいには $n$ までの素数が列挙され、$\sqrt{n}$ までの試算では 1 つの数 (@prop:pc-trial-division) がテストされます。
- ユークリッドの補題: 素数が $ab$ を割る場合、$a$ または $b$ (@thm:euclid-lemma) を割ります。それはベズーのアイデンティティに由来します。
- 素数は無限にあります (@thm:infinitely-many-primes)。$p_1 \cdots p_k + 1$ の素因数はリストにありません。ただし、素数間には任意の長さのギャップがあります (@prop:pc-prime-gaps)。
- 各 $n \geq 2$ には、素数への因数分解が 1 つだけあります (@thm:fundamental-theorem-arithmetic)。約数、gcd、lcm は指数 (@prop:pc-divisors) から読み取ることができます。
- $a \equiv b \pmod{n}$ は $n \mid a - b$ を意味します。つまり、$a$ と $b$ は同じ余り (@def:congruence、@prop:pc-same-remainder) を持ちます。剰余クラスは、この等価性の $n$ クラス (@def:residue-class) です。
- 合同式は加算、乗算、べき乗 (@prop:pc-congruence-arithmetic) できますが、因数は $n$ (@cor:pc-cancel) と互いに素である場合にのみキャンセルできます。
- 整数 $a$ は、$\gcd(a, n) = 1$ の場合に限り、逆モジュロ $n$ を持ち、拡張 Euclid アルゴリズムがそれを見つけます (@prop:inverse-mod-n)。
- フェルマー: 素数 $p \nmid a$ (@thm:fermat-little) の場合は $a^{p-1} \equiv 1 \pmod{p}$。オイラー: $\gcd(a, n) = 1$ (@prop:euler-theorem) の場合は $a^{\varphi(n)} \equiv 1 \pmod{n}$。 2 乗と乗算で大きなべき乗を高速に計算します (@alg:modpow)。
- 共素 $m$ および $n$ の場合、合同式 $x \equiv a \pmod{m}$ および $x \equiv b \pmod{n}$ には、一意のモジュロ $mn$ (@thm:chinese-remainder) という解があります。つまり、$\varphi(mn) = \varphi(m) \varphi(n)$（@prop:pc-phi-multiplicative）です。
- RSA は $n = pq$ と $e$ を公開し、$d$ と $ed \equiv 1 \pmod{(p-1)(q-1)}$ を秘密にします。次に、$m^{ed} \equiv m \pmod{n}$ (@prop:pc-rsa-correct) ですが、その安全性はファクタリングが難しいという信念に基づいています。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $a \equiv b \pmod{n}$ | $a$ は $b$ モジュロ $n$ と一致します。つまり、$n$ は $a - b$ を除算します。 @sec:congruences |
| $\mathbb{Z}_n$ | $n$ を法とする整数、$n$ を法とする合同による $\mathbb{Z}$ の商セット | |
| $\varphi(n)$ |オイラーのファイ関数: $1 \leq k \leq n$ と $n$ が互いに素である $k$ の数 | |
