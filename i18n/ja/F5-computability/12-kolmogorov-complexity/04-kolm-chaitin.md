---
title: チャイティンの不完全性定理
---

@thm:kolm-uncomputable の検索では、$g$ の値の代わりに証明を調べることができます。次に、理論は小さい $L$ についてのみ $C(x) > L$ を証明できることを示します。

## 算術の複雑さ

セット $\{ (n, L) : C(\mathrm{str}(n)) \le L \}$ は c.e.です。 by @prop:kolm-from-above。 @thm:ginc-ce-sigma-one により、$\mathcal{L}_A$ の $\Sigma_1$ 式 $\eta(u, v)$ が $\mathfrak{N}$ で定義されます。 $\eta$ を修正し、$\neg \eta(\bar{n}, \bar{L})$ という文を $x = \mathrm{str}(n)$ の「$C(x) > L$」と読みます。まさに$C(x) > L$の場合に当てはまります。

::: theorem thm:kolm-chaitin (Chaitin's incompleteness theorem) {lean="none: Mathlib has no proof system for first order logic"}
$T \supseteq \mathsf{Q}$ を $\mathcal{L}_A$ の c.e. で一貫した理論とする。公理のセット。 $T$ が $L \ge L_T$ で文 $\neg \eta(\bar{n}, \bar{L})$ がないことを証明するような数値 $L_T$ があります。ただし、有限数の文字列 $x$ を除くすべての文字列は $C(x) > L_T$ になります。
:::

::: proof
まず、$T$ の各定理 $\neg \eta(\bar{n}, \bar{L})$ は真です。それが偽の場合、$\eta(\bar{n}, \bar{L})$ は真の $\Sigma_1$ 文となるため、$\mathsf{Q}$ はそれを証明し (@thm:ginc-sigma-one-complete)、$T$ も同様になります。その場合、$T$ は矛盾します。

$T$ の定理は c.e. を形成します。セット（@thm:cenum-theories）。 $M_T$ を、$p$ 上で $L = \mathrm{num}(p)$ を設定し、$T$ の定理をリストし、$m \ge L$ で最初の定理 $\neg \eta(\bar{n}, \bar{m})$ で停止するマシンとします。 $\mathrm{str}(n)$と印刷されます。 $c_T = c_{M_T}$ を @thm:kolm-invariance の定数とし、$L_T$ を $L \ge \log_2(L + 1) + c_T$ の最小の $L$ とします。

$T$ が $\neg \eta(\bar{n}, \bar{m})$ を $m \ge L_T$ で証明するとします。次に、$M_T$ は $\mathrm{str}(L_T)$ で停止し、文字列 $x$ を出力します。これに対して、$T$ は $m' \ge L_T$ で $C(x) > m'$ を証明します。最初の段落までに $C(x) > m' \ge L_T$。でも
$$ C(x) \le C_{M_T}(x) + c_T \le |\mathrm{str}(L_T)| + c_T \le \log_2(L_T + 1) + c_T \le L_T , $$
矛盾です。最後に、各文字列には最大で $L_T$ の長さの記述があるため、最大 $2^{L_T + 1} - 1$ 文字列には $C(x) \le L_T$ が含まれます。
:::

@fig:kolm-chaitin は定理を導き出します。各長さ $n$ について、値 $C(x)$ は線 $n + c$ 上または下にあり、それらの半分以上は $n - 1$ 以上 (@thm:kolm-incompressible と $c = 1$) にあります。 $C$ に関する $T$ の定理はすべて $L_T$ 線より下にありますが、$C$ の値は上昇し続けます。

::: figure fig:kolm-chaitin {fig=f5-kolm-chaitin width=0.9}
$n = |x|$ に対する $C(x)$ の値。それらは $n + c$ ライン上または下にあり、各長さの文字列の半分以上がライン $n - 1$ 上または上にあります。一貫したC.E.理論 $T \supseteq \mathsf{Q}$ は、線 $L_T$ より下でのみ「$C(x) > L$」を証明します。その上のすべての真のステートメント「$C(x) > L_T$」は、$T$ では証明できません。
:::

## 2種類の不完全さ

クLeanの定理 (@thm:ginc-undecidable) は、そのような $T$ のそれぞれが未決定の文を残すことを示しています。 Chaitin の定理は、家族全体 [@chaitin1974] を与えます。真の $\Pi_1$ 文「$C(x) > L_T$」、すべてに 1 つですが、有限多数の $x$ はすべて証明できません。したがって、$T$ は、$L_T + 1$ 以上の長さの文字列が非圧縮であることを証明します。

第 9 章の Kleene の証明は第 8 章の帰納的に分離できない集合 (@thm:cenum-inseparable) から始まり、Chaitin の証明は Berry のパラドックスから始まります。 $L_T$ を $T$ の公理の正確な情報として読み取るべきではありません。それは、$U$、$\eta$、および定理をリストするプログラムによって異なります。

::: check chk:kolm-chaitin
1. $T$ に $\mathsf{Q}$ が含まれるという証明はどこで使用されますか?
2. $L_T > 3$ の場合、$T$ は、一部の $x$ について $C(x) > 3$ を証明できますか?
3. $M_T$ は、$T$ が $L_T$ よりも複雑であることが証明された文字列を検索します。これによって $T$ が矛盾しないのはなぜですか?
:::
