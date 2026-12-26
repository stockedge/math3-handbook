---
title: 概要
---

- ディオファントス集合は、整数係数を持つ多項式の解が $\mathbb{N}$ であるパラメーターの集合です。このようなセットは、$\vee$、$\wedge$、および $\exists$ (@def:mrdp-diophantine、@prop:mrdp-closure、@fig:mrdp-examples) で閉じられます。
- ディオファントス集合は c.e. であり、MRDP 定理はその逆を与えます。つまり、ヒルベルトの 10 番目の問題にはアルゴリズムがなく、普遍方程式と素数の多項式 (@thm:mrdp-ce、@thm:mrdp-mrdp、@thm:mrdp-tenth、@prop:mrdp-primes) が存在します。
- $x^2 - (a^2 - 1) y^2 = 1$ の解がペル列です。それらの合同式とステップダウン補題により、剰余 (@def:mrdp-pell-sequence、@thm:mrdp-pell-solutions、@prop:mrdp-congruences、@prop:mrdp-step-down) からインデックスが復元されます。
- $y = y_k(a)$ と $m = n^k$ はディオファンティンであり、二項、階乗、積、および $\preceq$ (@thm:mrdp-exponential、@prop:mrdp-binomial) も同様です。
- 中国の剰余定理は、有界 $\forall$ を 1 つの数値 (@thm:mrdp-bounded、@cor:mrdp-bounded) にパックします。
- MRDP 定理の 2 つの証明: 有界式の帰納法によるものと、レジスター マシン実行の数字によるもの (@prop:mrdp-register、@alg:mrdp-arithmetize)。

|記号 |意味 |セクション |
| --- | --- | --- |
| $x_n(a)$、$y_n(a)$ |ペル シーケンス、$x_n + y_n \sqrt{a^2 - 1} = (a + \sqrt{a^2 - 1})^n$ | |
| $a \preceq b$ | $a$ の各 2 進数字 $1$ は、$b$ の数字 $1$ です。 @sec:mrdp-exponential |
