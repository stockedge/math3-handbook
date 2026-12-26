---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:prec-initial
1. $(x, y, z) \mapsto y$は$\operatorname{proj}^3_2$です。 2 つの引数の定数 $2$ は $\operatorname{succ} \circ \operatorname{succ} \circ \operatorname{zero} \circ \operatorname{proj}^2_1$ です。
2. $h(5, 7) = \operatorname{succ}(\operatorname{succ}(7)) = 9$。
3. 初期関数のすべての構成は定数 $c$ または $x_i + c$ の形式であり、$x + y$ はどちらでもありません。定数ではなく、$x + y = x_1 + c$ は $y = c + 1$ で失敗し、$x + y = x_2 + c$ は $x = c + 1$ で失敗します。
:::

::: answer chk:prec-recursion
1. $\operatorname{pow} = \operatorname{Rec}(\operatorname{succ} \circ \operatorname{zero}, \operatorname{mult} \circ (\operatorname{proj}^3_3, \operatorname{proj}^3_1))$。
2. $h(x, 0) = x$ と $h(x, y + 1) = h(x, y)^2$、つまり $h(2, \cdot) = 2, 4, 16, 256$ と $h(x, y) = x^{2^y}$。
3. $3y + 2$ は、$\operatorname{add}(5, 4)$ の場合は $14$、$\operatorname{add}(4, 5)$ の場合は $17$ を呼び出します。カウントは 2 番目の引数のみに依存します。
:::

::: answer chk:prec-predicates
1. $\mu y \le 10 \, [\, y^2 > 30 \,] = 6$、$5^2 = 25 \le 30 < 36$以降。バインドされた $4$ では、$y$ は該当せず、値は $4 + 1 = 5$ になります。
2. $w = 0, 1, 2, 3$ の製品は $1$、$1 \cdot 1 = 1$、$1 \cdot 1 \cdot 0 = 0$、$0$ であるため、合計は $2$ となります。
3. $7 = T(3) + 1$、つまり $m + n = 3$ と $n = 1$: $\pi_1(7) = 2$ と $\pi_2(7) = 1$。次に、$\operatorname{tl}(5) = 1$、$\operatorname{tl}(1) = 0$から、$\operatorname{code}(1, 0) = \operatorname{cons}(1, \operatorname{cons}(0, 0)) = \operatorname{cons}(1, 1) = 1 + \pi(1, 1) = 1 + T(2) + 1 = 5$、$\operatorname{lh}(5) = 2$となります。
:::

::: answer chk:prec-loop
1. $2x$ を計算します。$R_0$ は $x$ から始まり、ループはそれに $1$ を $x$ 回追加します。本体に $R_1 \leftarrow R_1 + 1$ がある場合でも、ループの開始時に $R_1$ が 1 回読み取られるため、依然として $2x$ を計算します。
2. $R_0 \leftarrow 0$; $R_2 \leftarrow 0$; $\mathrm{LOOP}\ R_1\ \mathrm{DO}\ R_0 \leftarrow R_2;\ R_2 \leftarrow R_2 + 1\ \mathrm{END}$。 $i$、$R_2 = i$、$R_0 = i - 1$を通過した後、$x \ge 1$の場合は$R_0 = x - 1$、$x = 0$の場合は$R_0 = 0$でプログラムが終了します。
3. 外側のループの前の命令は $4$ をカウントし、$y$ を通過する命令は $4 + y(1 + (y - 1)!)$ をカウントします。したがって、FactL は、$0$ に対して $4$ 命令を、$1$ に対して $4 + 6 = 10$ を、$2$ に対して $10 + 8 = 18$ 命令を作成します。
:::

::: answer chk:prec-course-of-values
1. $\overline{h}(3) = \operatorname{code}(F_2, F_1, F_0) = \operatorname{code}(1, 1, 0) = \operatorname{cons}(1, \operatorname{cons}(1, \operatorname{cons}(0, 0)))$。
2. $y = 0$の場合は$g(y, z) = 1$、$y \ge 1$の場合は$g(y, z) = \sum_{1 \le i \le y} \operatorname{entry}(z, i)$。値は $1, 1, 2, 4, 8$ なので、$h(4) = 8$ になります。
3. 履歴 $\overline{h}(x, y)$ の長さは $y$ であるため、エントリ $1$ から $y$ は、値 $h(x, y - 1)$ から $h(x, 0)$ になります。 $i > y$ の場合、$\operatorname{entry}$ は、@prop:prec-coding での定義により $0$ になります。
:::

::: answer chk:prec-ackermann
1. $A(1, 2) = A(0, A(1, 1)) = A(1, 1) + 1$、$A(1, 1) = A(1, 0) + 1$、$A(1, 0) = A(0, 1) = 2$、つまり $A(1, 2) = 4 = 2 + 2$。そして$A(2, 0) = A(1, 1) = 3$、$A(2, 1) = A(1, 3) = 5$、$A(2, 2) = A(1, 5) = 7 = 2 \cdot 2 + 3$。
2. スタックは $1, 2$ です。 $0, 1, 1$; $0, 0, 1, 0$; $0, 0, 0, 1$; $0, 0, 2$; $0, 3$;そして$4$。実行には $6$ ステップ、つまり $N(1, 2) = 2 \cdot 2 + 2$ がかかります。
3. $\operatorname{proj}^1_1$ にはバインドされた $0$ があります。 $\operatorname{succ}$ には $1$ があり、$\operatorname{proj}^3_3$ には $0$ があるため、構成は $K + 2 = 3$ になります。再帰 $M = 3$ と $K = \max(4, 2) = 4$ の場合、証明により束縛された $6$ が得られます。バインドされた $2$ も同様です: $x + y \le 2t < 2t + 3 = A(2, t)$ と $t = \max(x, y)$。バインドされた $1$ は $A(1, 2) = 4 = 2 + 2$ ではありません。
:::

::: answer chk:prec-diagonal
1. $\operatorname{cons}(1, 0) = 1 + \pi(1, 0) = 1 + T(1) = 2$。 $\operatorname{cons}(1, 2) = 1 + T(3) + 2 = 9$。 $\operatorname{cons}(2, 9) = 1 + T(11) + 9 = 1 + 66 + 9 = 76$。
2. $f_7(7) = \operatorname{proj}^1_1(\operatorname{zero}(7)) = 0$、つまり$d(7) = 1$。
3. 引数は、原始帰納関数のみのリスト $f_0, f_1, \dots$ に対して対角化し、$d$ がそれらのそれぞれと異なることを示します。関数が計算可能なすべての関数と異なることを示すには、それらすべての計算可能なリストが必要ですが、@sec:prec-diagonal の最初の点は、計算可能なリストが存在しないことを示しています。さらに、$A(n, n)$ はそれ自体が全体であり計算可能であるため、それ自体と違いはありません。
:::

## 演習

::: solution exr:prec-pred
1. @sec:prec-initial に示すように、初期関数の構成は定数または $x_1 + c$ です。 $\operatorname{pred}(0) = 0 \ne 1 = \operatorname{pred}(2)$ 以降、$\operatorname{pred}$ は定数ではありません。また、$\operatorname{pred}(0) = \operatorname{pred}(1)$ 以降、$x_1 + c$ ではありません。
2. $h(0) = 0$、$h(1) = \operatorname{proj}^2_1(0, 0) = 0$、$h(2) = \operatorname{proj}^2_1(1, 0) = 1$、$h(3) = \operatorname{proj}^2_1(2, 1) = 2$。評価では、再帰に対して 1 回の呼び出しが行われ、3 つのステップごとに 1 回ずつ、合計 $4$ が行われます。
:::

::: solution exr:prec-ackermann-hand
$A(1, 0) = A(0, 1) = 2$、$A(1, 1) = A(0, A(1, 0)) = 3$、$A(1, 2) = A(0, A(1, 1)) = 4$、$A(1, 3) = A(0, A(1, 2)) = 5 = 3 + 2$。続いて$A(2, 0) = A(1, 1) = 3$、$A(2, 1) = A(1, A(2, 0)) = A(1, 3) = 5$、$A(2, 2) = A(1, A(2, 1)) = A(1, 5)$。相変わらずの展開、$A(1, 5) = 7 = 2 \cdot 2 + 3$。
:::

::: solution exr:prec-loop-monus
$\operatorname{sg}$の場合: $R_0 \leftarrow 0$; $\mathrm{LOOP}\ R_1\ \mathrm{DO}\ R_0 \leftarrow 0;\ R_0 \leftarrow R_0 + 1\ \mathrm{END}$。 $x \mathbin{\dot -} y$ の場合、@chk:prec-loop の $\operatorname{pred}$ のプログラムを $R_2$ のループ内に置き、各パスでクリアされる新しいレジスターを使用します。
$$ R_0 \leftarrow R_1;\ \mathrm{LOOP}\ R_2\ \mathrm{DO}\ R_3 \leftarrow 0;\ R_4 \leftarrow 0;\ \mathrm{LOOP}\ R_0\ \mathrm{DO}\ R_3 \leftarrow R_4;\ R_4 \leftarrow R_4 + 1\ \mathrm{END};\ R_0 \leftarrow R_3\ \mathrm{END}. $$
$5, 2$ では、レジスタ $R_0$ は $5, 4, 3$ になり、結果は $3$ になります。 $2, 5$ では $2, 1, 0, 0, 0, 0$ になり、結果は $0$ になります。
:::

::: solution exr:prec-divides
量化子を使用すると、$\exists q \le y \, [\, q \cdot x = y \,]$ の場合は $x \mid y$ になります。 $x \ge 1$ が $y$ を割る場合、商 $q = y / x$ は最大でも $y$ であるため、境界では何も失われません。 $x = 0$ の場合、式は $y = 0$ となります。 @thm:prec-closure のパート 2 と 3 では、述語は基本的な帰納的です。

残り: $\chi(x, y) = \overline{\operatorname{sg}}(\operatorname{rem}(y, x))$。 $x \ge 1$、$\operatorname{rem}(y, x) = 0$ の場合は、まさに $x \mid y$ のときです。 $x = 0$ の場合、@sec:prec-predicates の式は $\operatorname{rem}(y, 0) = y \mathbin{\dot -} 0 = y$ を与えます。これは、$y = 0$ の場合、正確には $0$ になります。したがって、2 つの方法はすべての $x$ と $y$ で一致します。
:::

::: solution exr:prec-prime-bound
1. 数値 $N = p_0 \cdots p_n + 1 \ge 2$ には素因数 $q$ があります。各 $p_i$ は $N$ 上に残りの $1$ を残すため、$q$ はそれらのどれでもなくなり、$q > p_n$ になります。つまり$p_{n + 1} \le q \le N$。現在は $p_0 = 2 = 2^{2^0}$、すべての $i \le n$ が $p_i \le 2^{2^i}$ の場合、
$$ p_{n + 1} \le 2^{2^0 + 2^1 + \cdots + 2^n} + 1 = 2^{2^{n + 1} - 1} + 1 \le 2^{2^{n + 1}}. $$
2. $p_n$ は、その下に正確に $n$ の素数がある 1 つの素数 $y$、および $p_n \le 2^{2^n}$ です。それで
$$ p_n = \mu y \le 2^{2^n} \, \Bigl[\, y \text{ prime} \wedge \sum_{z < y} \chi_{\mathrm{prime}}(z) = n \,\Bigr], $$
@thm:prec-closure によって構築された述語の、プリミティブ再帰境界 $n \mapsto 2^{2^n}$ を使用した有界最小化。
:::

::: solution exr:prec-row-three
$n$ の誘導により。 $A(3, 0) = A(2, 1) = 5 = 2^3 - 3$。 $A(3, n) = 2^{n + 3} - 3$の場合は$A(3, n + 1) = A(2, A(3, n)) = 2(2^{n + 3} - 3) + 3 = 2^{n + 4} - 3$。
:::

::: solution exr:prec-ackermann-rows
1. $n$ の誘導により。 $A(4, 0) = A(3, 1) = 2^4 - 3 = 13$、および$2 \uparrow\uparrow 3 = 2^{2^2} = 16$。 $A(4, n) = 2 \uparrow\uparrow (n + 3) - 3$ の場合は、@exr:prec-row-three
$$ A(4, n + 1) = A(3, A(4, n)) = 2^{A(4, n) + 3} - 3 = 2^{2 \uparrow\uparrow (n + 3)} - 3 = 2 \uparrow\uparrow (n + 4) - 3. $$
2. $A(4, 2) = 2^{65\,536} - 3$。 $65\,536 \log_{10} 2 \approx 19\,728.3$ であるため、$2^{65\,536}$ のパワーは約 $2.0 \cdot 10^{19\,728}$ であり、$3$ を減算しても桁数は変わりません ($19\,729$)。
:::

::: solution exr:prec-fibonacci
$y \le 1$ の場合は $g(y, z) = y$、$y \ge 2$ の場合は $g(y, z) = \operatorname{entry}(z, 1) + \operatorname{entry}(z, 2)$、ケース別の定義。すると、$\overline{F}(4)$は$(F_3, F_2, F_1, F_0) = (2, 1, 1, 0)$のコードになります。履歴には、あるステップから次のステップまで以前のすべての値が保持されますが、$a, b$ ペアでは最後の 2 つの値のみが保持されます。どちらも原始的な帰納的であり、ペアの方が安価です。そのコードは小さいままですが、履歴はステップごとに増加します。
:::

::: solution exr:prec-rows-pr
1. $0$ 行は $\operatorname{succ}$ です。行 $A_m$ に項 $t_m$ がある場合、行 $m + 1$ は $t_{m + 1} = \operatorname{Rec}(A(m, 1), t_m \circ \operatorname{proj}^2_2)$ になります。これは固定数の $A(m + 1, 0) = A(m, 1)$ から始まり、そのステップは $h(n + 1) = A_m(h(n))$、つまり @eq:prec-ackermann です。
2. 各行には独自の用語があり、$t_{m + 1}$ には $t_m$ が含まれるため、用語は $m$ とともに増加します。 2 つの引数の原始帰納関数は 1 つの項で指定する必要があります。$m$ は項の一部ではなく引数です。 @thm:prec-ackermann-not-pr は、単一の用語では機能しないことを示しています。
:::

::: solution exr:prec-ackermann-steps
$N(1, 0) = 1 + N(0, 1) = 2$、$N(1, n + 1) = 1 + N(1, n) + N(0, A(1, n)) = N(1, n) + 2$、つまり $N(1, n) = 2n + 2$。次に、$N(2, 0) = 1 + N(1, 1) = 5$と
$$ N(2, n + 1) = 1 + N(2, n) + N(1, 2n + 3) = N(2, n) + 4n + 9. $$
式 $2n^2 + 7n + 5$ は、$n = 0$ で $5$ となり、$n$ から $n + 1$ まで $2(2n + 1) + 7 = 4n + 9$ ずつ増加します。 $n \le 5$ の値 $5, 14, 27, 44, 65, 90$ は表の値です。
:::

::: solution exr:prec-diagonal-max
1. $D(x)$ を計算するには、@thm:prec-diagonal の証明と同様に $f_0, \dots, f_x$ のコードを見つけ、それぞれを $x$ で評価し、最大値に $1$ を加えた値を取得します。すべての単項プリミティブ再帰 $f$ は $f_e$ の一部であり、$x \ge e$ の場合、最大値には $f_e(x)$ が含まれるため、$D(x) > f(x)$ になります。
2. $D = f_e$ の場合、パート 1 による $D(e) > f_e(e) = D(e)$ ですが、これは false です。この議論は斜めの議論ですが、その結論は @thm:prec-ackermann-dominates のように成長に関するものです。$D$ は最終的には $n \mapsto A(n, n)$ と同様に、すべての原始帰納関数を超えます。
:::

::: solution exr:prec-loop-depth-one
最大 $1$ の深さのすべてのプログラム $P$ が、次のプロパティを持つ定数 $c_P \ge 1$ を持っていることを示します。すべてのレジスタが開始時に最大 $B \ge 1$ である場合、すべてのレジスタは終了時に最大 $c_P B$ になります。 $R_i \leftarrow 0$、$R_i \leftarrow R_j$、$c = 1$用。 $R_i \leftarrow R_i + 1$、$B + 1 \le 2B$の場合は$c = 2$。命令のリストを表示するには、定数を乗算します。深さ $0$ および $q$ 命令の $Q$ を含むループ $\mathrm{LOOP}\ R_i\ \mathrm{DO}\ Q\ \mathrm{END}$ の場合: インクリメントのみが最大レジスターを増加させ、コピーはそれを超えないため、パスは最大 $q$ だけ最大レジスターを増加させます。ループは最大で $B$ パスを実行するため、最終的にすべてのレジスタは最大で $B + qB$ および $c = 1 + q$ になります。

開始時にレジスタは $x_1, \dots, x_k$ とゼロを保持し、最大でもすべて $B = \max x + 1$ になります。つまり、$f(x) \le c_P (\max x + 1)$。深さ $1$ のプログラムが $x \cdot y$ を計算した場合、すべての $n$ に対して $n^2 \le c_P (n + 1)$ が計算されますが、$n = c_P + 1$ ($n^2 = c_P n + n > c_P n + c_P$) では失敗します。
:::

::: solution exr:prec-loop-while
1. 新しいレジスタ $T$ および $U$ を使用すると、命令 $R_i \leftarrow R_i \mathbin{\dot -} 1$ は $T \leftarrow 0;\ U \leftarrow 0;\ \mathrm{LOOP}\ R_i\ \mathrm{DO}\ T \leftarrow U;\ U \leftarrow U + 1\ \mathrm{END};\ R_i \leftarrow T$ になり、$\mathrm{IF}\ R_i = 0\ \mathrm{THEN}\ Q\ \mathrm{END}$ は $T \leftarrow 0;\ T \leftarrow T + 1;\ \mathrm{LOOP}\ R_i\ \mathrm{DO}\ T \leftarrow 0\ \mathrm{END};\ \mathrm{LOOP}\ T\ \mathrm{DO}\ Q\ \mathrm{END}$ になります。最後のループは、$R_i = 0$ の場合は $Q$ を 1 回実行し、それ以外の場合は実行しません。各変換は最初に新しいレジスタをクリアするため、ループ内でも機能します。すべての新しい命令を置き換えると、同じ機能の LOOP プログラムが得られます。
2. @alg:prec-ackermann のスタックをレジスタ $Z$ にコードとして先頭から保持します。コードのステップは、基本的な再帰関数 $\operatorname{step}(z)$ であり、$\operatorname{hd}(\operatorname{tl}(z)) = 0$ および $\operatorname{hd}(z) = 0$ の場合、@exr:prec-ackermann-graph のように $\operatorname{cons}$ を使用し、$\operatorname{sg}(\operatorname{lh}(z) \mathbin{\dot -} 1)$ も同様です。 @thm:prec-loop にはそれぞれ LOOP プログラムがあり、そこにある証明のようにサブルーチンとして実行されます。プログラムは、$Z \leftarrow \operatorname{code}(R_2, R_1)$ と $F \leftarrow \operatorname{sg}(\operatorname{lh}(Z) \mathbin{\dot -} 1)$ を設定し、次に $\mathrm{WHILE}\ F \ne 0\ \mathrm{DO}\ Z \leftarrow \operatorname{step}(Z);\ F \leftarrow \operatorname{sg}(\operatorname{lh}(Z) \mathbin{\dot -} 1)\ \mathrm{END}$ を実行し、$R_0 \leftarrow \operatorname{hd}(Z)$ で終了します。 @prop:prec-ackermann-computableでは$A(x_1, x_2)$で停止します。プログラム $R_0 \leftarrow 0;\ R_0 \leftarrow R_0 + 1;\ \mathrm{WHILE}\ R_0 \ne 0\ \mathrm{DO}\ R_0 \leftarrow R_0 + 1\ \mathrm{END}$ は決して停止しません。そのため、WHILE プログラムは LOOP プログラムよりも多くの関数を計算し、一部の実行は終了しません。
:::

::: solution exr:prec-ackermann-graph
1. ステップでは、最も内側のアプリケーション $A(a_j, b)$ のみが変更されます。 $a_j = 0$ の場合は、$b + 1 = A(0, b)$ に置き換えられます。 $a_j > 0$ と $b = 0$ の場合は、$A(a_j - 1, 1) = A(a_j, 0)$ によって。それ以外の場合は $A(a_j - 1, A(a_j, b - 1)) = A(a_j, b)$ によります。それぞれ@eq:prec-ackermannの方程式なので値は変わりません。 @prop:prec-ackermann-monotone のパート 1 により、各 $j$ アプリケーションは少なくとも $1$ を追加するため、値は少なくとも $b + j$ になります。
2. 最初のスタック $m, n$ の値は $A(m, n) = v$ であり、以降のすべてのスタックも同様です。したがって、$b + j \le v$: スタックには $j + 1 \le v + 1$ 番号と $b \le v$ があります。上部の下にある数字 $a_i$ は最大でも $m$ です。これは、ステップによって上部の下に押し込まれるのは $m' - 1$ と $m'$ だけです (以前は $m'$ でした)。上部の下に $j$ の番号を持つスタックは、最大 $(m + 1)^j (v + 1)$ の方法で選択でき、$\sum_{j \le v} (m + 1)^j (v + 1) \le (v + 1)^2 (m + 1)^v$ の方法で選択できます。実行が停止するため、スタックが 2 回発生することはありません。スタックが繰り返されると、その後の実行全体が繰り返されます。したがって、実行に必要なステップ数は $K(m, v)$ よりも少なくなります。
3. スタック $a_1, \dots, a_j, b$ を $z = \operatorname{code}(b, a_j, \dots, a_1)$ としてコーディングします。 $b = \operatorname{hd}(z)$、$a = \operatorname{hd}(\operatorname{tl}(z))$、$r = \operatorname{tl}(\operatorname{tl}(z))$の場合、$\operatorname{lh}(z) < 2$の場合は$\operatorname{step}(z)$を$z$とし、それ以外の場合は$a = 0$の場合は$\operatorname{cons}(b + 1, r)$、$a > 0 = b$の場合は$\operatorname{cons}(1, \operatorname{cons}(a - 1, r))$、$a, b > 0$の場合は$\operatorname{cons}(b - 1, \operatorname{cons}(a, \operatorname{cons}(a - 1, r)))$とします。これはケース別の定義であるため、基本帰納的であり、$t$ での基本再帰によって $t$ 回適用されるステップである $\operatorname{run}(z, t)$ も同様です。今
$$ A(m, n) = v \iff \operatorname{run}\bigl(\operatorname{code}(n, m), K(m, v)\bigr) = \operatorname{code}(v). $$
左側が成立する場合、ランはパート 2 までに $K(m, v)$ ステップ以内の $v$ で終了し、そのままになります。右側が成立した場合、実行は $v$ で終了しているため、$A(m, n) = v$ になります。右側は、$m, n, v$ のプリミティブ再帰述語です。
4. 検索 $\mu v \le b(m, n) \, [A(m, n) = v]$ には、プリミティブ再帰境界 $b(m, n) \ge A(m, n)$ が必要です。このような制限がある場合、$n \mapsto A(n, n)$ は @thm:prec-ackermann-not-pr に対して原始帰納的になります。したがって、$A$ を制限する原始的な再帰関数はなく、グラフは簡単ですが、関数は簡単ではありません。
:::

::: solution exr:prec-ackermann1928
1. この文書では、$n \ge 3$ の $\varphi(a, b, 0) = a + b$、$\varphi(a, 0, 1) = 0$、$\varphi(a, 0, 2) = 1$、$\varphi(a, 0, n) = a$、および $\varphi(a, b + 1, n + 1) = \varphi(a, \varphi(a, b, n + 1), n)$ を定義しています。レベル $1$ は、$0$ から始まる前の値に $a$ を追加するため、$\varphi(a, b, 1) = a \cdot b$ になります。レベル $2$ は、$1$ から開始して $a$ を乗算し、$\varphi(a, b, 2) = a^b$ となります。レベル $3$ は、$a$ を $a$ から始まる前の値に上げるため、$\varphi(a, b, 3)$ は $a$ の $b + 1$ コピーのタワーになります。
2. 概要として、アッカーマンは、この章の再帰によって構築されたすべての関数が、その定義の帰納法によって、固定レベルの $\varphi$ によって制限されることを示しています。関数 $\varphi$ 自体は、そのレベルが引数であるため、そうではありません。これは、$A$ の行の代わりに $\varphi$ のレベルを備えた @thm:prec-ackermann-dominates の計画です。
:::

::: solution exr:prec-peter1935
1. Péter は行を関数 $\varphi_m$ として書き込み、$\varphi_0(n) = 2n + 1$ から始まり、$\varphi_{m + 1}(0) = \varphi_m(1)$ および $\varphi_{m + 1}(n + 1) = \varphi_m(\varphi_{m + 1}(n))$ [@peter1935, p. 56] となります。ロビンソンは最後の 2 つの方程式を保持し、行を 2 つの引数の 1 つの関数として書き込み、最初の行を $A(0, n) = n + 1$ [@robinson1948] に置き換えます。これらの選択では、各行は、@eq:prec-ackermann-iterate のように、$1$ から開始される前の行の反復になります。 $1$ と $2$ の行は、$n + 2$ と $2n + 3$ として出力され、@sec:prec-ackermann の証明には 3 つの式だけが必要です。
2. 対角引数には、基本再帰関数のリストと、$x$ で $e$ 番目の関数を評価する方法が必要です。 @thm:prec-diagonal は、用語のコードからリストを取得し、スタックを備えたプログラムによって評価します。ピーターは 1936 年の計算可能性の定義より前に書いたので、プログラムに訴えることができませんでした。彼女は、対角関数が、原始的な再帰よりも一般的な種類の再帰の方程式によって与えられることを示さなければなりませんでした。 $e$ 番目の関数の $e$ 番目の値を変更するという考え方は同じです。
:::

::: solution exr:prec-compute
1. テスト `TestAckermann` は、`AckStack` を `Ack` と比較し、$m \le 3$ と $n \le 6$ については @eq:prec-ackermann-iterate と `AckSteps` の行をチェックし、`TestStackTrace` は $n \le 5$ のステップと高さを出力します。 $m \ge 1$ の場合、高さは $A(m, n)$ です。 $m = 0$ の場合、スタックは最初の 2 つの数値を超えることはないため、高さは $2$ になります。
2. `-short` がない場合、`TestAckermann` は `AckStack(4, 1, nil)`: $65\,533$ の $2\,862\,984\,010$ ステップを、最高の $65\,533$ 数値スタックで実行します。テストには負荷の高いサーバーで約 1 分かかりました。ステップは、ポップする数値より最大 1 つ大きい数値 ($n' + 1$) をプッシュするため、スタック上の最大数値はステップごとに最大 $1$ ずつ増加します。 $4$ で開始し、$A(4, 2) = 2^{65\,536} - 3$ で終了するため、実行には少なくとも $2^{65\,536} - 7$ ステップが必要で、これはコンピューターが実行できるステップをはるかに超えています。
3. テスト `TestCalls` は、$\operatorname{mult}(3, 4) = 12$ に対する $58$ 呼び出し、小さい $x$ および $y$ に対するカウント $2 + y(3x + 5)$、および $4! = 24$ に対する $178$ 呼び出しをチェックします。
:::

::: solution exr:prec-lean
`exists_lt_ack_of_nat_primrec` は次のように言います: `f : ℕ → ℕ` に対して `Nat.Primrec f` の場合は、`∃ m, ∀ n, f n < ack m n`。 $k = 1$の@thm:prec-ackermann-dominatesです。 Mathlib の `Nat.Primrec` は 1 つの引数の関数を処理し、複数の引数をペアとしてコーディングします。そのため、1 つの引数で十分です。 `ack_three`は`ack 3 n = 2 ^ (n + 3) - 3`と言い、`norm_num`はそれで書き換えて演算を終了します。 (`ack_three` は `simp` 補題であるため、`simp` 自体も目標を閉じます。)

```lean
import Mathlib

example : ack 3 2 = 29 := by
  norm_num [ack_three]

#check @exists_lt_ack_of_nat_primrec
#check @not_primrec₂_ack
```
:::
