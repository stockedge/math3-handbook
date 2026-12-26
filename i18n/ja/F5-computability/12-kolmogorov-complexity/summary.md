---
title: 概要
---

- $C(x)$ は、$x$ の $U$ の最短プログラムの長さです。不変性定理により、定数 (@def:kolm-complexity、@thm:kolm-invariance、@prop:kolm-upper) までは $U$ から独立します。
- $n$ よりも短い $2^n - 1$ プログラムがあるため、圧縮できない文字列が存在し、ほとんどの文字列は圧縮不可能に近いものになります (@def:kolm-incompressible、@thm:kolm-incompressible、@alg:kolm-count)。
- ベリーのパラドックスは、$C$ の計算可能なすべての下限が有界であることを示しています。 $C$ は上記 (@thm:kolm-uncomputable、@prop:kolm-from-above) から計算できます。
- 一貫したC.E.理論 $T \supseteq \mathsf{Q}$ は、$L < L_T$ (@thm:kolm-chaitin) についてのみ $C(x) > L$ を証明します。
- プレフィックスのないマシンは、Kraft の不等式を満たします。 $\Omega$ の最初の $n$ ビットは、最大 $n$ (@def:kolm-prefix-free、@prop:kolm-kraft、@def:kolm-omega、@thm:kolm-omega-halting) の長さのプログラムの停止を決定します。
- 非圧縮文字列は、素数が無限に存在し、1 つのテープで回文 (@prop:kolm-primes、@thm:kolm-palindromes) に対して $n^2$ ステップが必要であることを証明します。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathrm{str}(n)$、$\mathrm{num}(x)$ |文字列番号 $n$、文字列 $x$ の番号 | |
| $\hat{s}$ |コード$1^{\lvert s \rvert} 0 s$ | |
| $C_M(x)$、$C(x)$ | $M$ と $U$ の複雑さ | |
| $C_s(x)$ | $s$ 段階での $C(x)$ の近似 | |
| $L_T$ | $T$ の Chaitin の定理の限界 | |
| $K_M(x)$、$K(x)$ |プレフィックスのない複雑さ | |
| $\Omega_M$、$\Omega$ |停止確率 | |
