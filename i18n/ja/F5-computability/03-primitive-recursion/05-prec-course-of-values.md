---
title: 「価値観の再帰」
---

スキーマ @eq:prec-schema は、1 つの値 $h(x, y)$ から $h(x, y + 1)$ を与えます。多くの再帰はさらに遡ります。フィボナッチ数は前の 2 つの値を使用し、D1 のカタロニア数はそれらすべてを使用します。このセクションでは、そのような再帰がクラス内にとどまることを示します。第 1 章のコードは多くの値を 1 つにパックし、プリミティブな再帰がそのパックを運びます。

## 複数の機能を一度に

いくつかの関数を一緒に定義し、各ステップでそれらすべての最後の値を使用することができます。 $f_1, \dots, f_n \colon \mathbb{N}^k \to \mathbb{N}$ と $g_1, \dots, g_n \colon \mathbb{N}^{k + 1 + n} \to \mathbb{N}$ をプリミティブ再帰とし、次のようにします。
$$ h_j(x, 0) = f_j(x), \qquad h_j(x, y + 1) = g_j\bigl(x, y, h_1(x, y), \dots, h_n(x, y)\bigr) \quad (1 \le j \le n). $$
したがって、各 $h_j$ はプリミティブ帰納的です。確かに$H(x, y) = \operatorname{code}(h_1(x, y), \dots, h_n(x, y))$は満たします
$$ H(x, 0) = \operatorname{code}(f_1(x), \dots, f_n(x)), \qquad H(x, y + 1) = \operatorname{code}\bigl(g_1(x, y, e_1, \dots, e_n), \dots, g_n(x, y, e_1, \dots, e_n)\bigr), $$
$e_i = \operatorname{entry}(H(x, y), i)$で。これは、@prop:prec-coding および $h_j(x, y) = \operatorname{entry}(H(x, y), j)$ による原始的な再帰です。 @thm:prec-loop の証明では、ループのレジスターに同じデバイスを使用しました。

フィボナッチ数 $F_0 = 0$、$F_1 = 1$、$F_{y + 2} = F_{y + 1} + F_y$ は、$a(y) = F_y$ と $b(y) = F_{y + 1}$ のペアとして次のようになります。
$$ a(0) = 0, \quad b(0) = 1, \qquad a(y + 1) = b(y), \quad b(y + 1) = a(y) + b(y). $$
ループはプログラムと同様に最後の 2 つの値を保持し、$F_y$ に対する F1 の再帰呼び出しで $F_y$ のように増加する呼び出し数を必要とする $y$ パスを実行します。

## 以前のすべての値

$h \colon \mathbb{N}^{k + 1} \to \mathbb{N}$ の場合、$(x, y)$ での $h$ の *履歴* は、すべての以前の値のコードであり、最新のものから順に表示されます。
$$ \overline{h}(x, y) = \operatorname{code}\bigl(h(x, y - 1), h(x, y - 2), \dots, h(x, 0)\bigr), $$
$\overline{h}(x, 0) = \operatorname{code}() = 0$で。次に、$1 \le i \le y$ の $\operatorname{entry}(\overline{h}(x, y), i) = h(x, y - i)$。 $x$、$y$、$\overline{h}(x, y)$から$h(x, y)$が与えられる定義は**値コース再帰**による定義です。 $y$ の強い帰納法により、最大 1 つの関数が定義されます。以下の証明は、関数が 1 つ定義されていることを示しています。

::: proposition prop:prec-course-of-values (Course-of-values recursion) {lean="none: the proof needs the coding of sequences, which this library has not stated yet"}
$g \colon \mathbb{N}^{k + 2} \to \mathbb{N}$ を原始帰納とし、$h \colon \mathbb{N}^{k + 1} \to \mathbb{N}$ を満足させます。
$$ h(x, y) = g\bigl(x, y, \overline{h}(x, y)\bigr) $$ {#eq:値の事前コース}
すべての $x$ および $y$。したがって、$h$ は原始帰納的です。 $x$ がなくても、$g \colon \mathbb{N}^2 \to \mathbb{N}$ と $h \colon \mathbb{N} \to \mathbb{N}$ についても同様です。
:::

::: proof
履歴は、前に置くと、一度に 1 つの値ずつ増加します。
$$ \overline{h}(x, 0) = 0, \qquad \overline{h}(x, y + 1) = \operatorname{cons}\bigl(h(x, y), \overline{h}(x, y)\bigr) = \operatorname{cons}\bigl(g(x, y, \overline{h}(x, y)), \overline{h}(x, y)\bigr). $$
$\operatorname{code}(a_1, a_2, \dots, a_m) = \operatorname{cons}(a_1, \operatorname{code}(a_2, \dots, a_m))$ であるため、2 番目の方程式が成り立ちます。右辺は $x$、$y$、$\overline{h}(x, y)$ の原始帰納関数です。したがって、$\overline{h}$ は原始帰納によって定義され、原始帰納です。そうすると$h(x, y) = g(x, y, \overline{h}(x, y))$が合成になります。 $x$ がない場合、再帰は $\operatorname{Rec}(0, \cdot)$ になります。
:::

最新の値を持つ順序が最初にステップを単一の $\operatorname{cons}$ にします。最も古い値を最初にすると、ステップは新しい値を最後に置く必要がありますが、これも原始的な帰納的ですが、より長い証明が必要です。

例として、$y \ge 1$ のカタロニア語番号 $C_0 = 1$ および $C_{y} = \sum_{i < y} C_i \, C_{y - 1 - i}$ は、$y$ ノード (D1、@def:catalan-number) を持つバイナリ ツリーをカウントします。ここでは $i < y$ の $C_i = \operatorname{entry}(\overline{C}(y), y - i)$ です。したがって、そのステップは
$$ g(y, z) = \begin{cases} 1 & \text{if } y = 0, \\ \sum_{i < y} \operatorname{entry}(z, y - i) \cdot \operatorname{entry}(z, i + 1) & \text{if } y \ge 1, \end{cases} $$
$C_{y - 1 - i} = \operatorname{entry}(\overline{C}(y), i + 1)$以来。これは有界合計であり、場合別の定義であるため、$y \mapsto C_y$ は @prop:prec-course-of-values による原始帰納的です。値は$1, 1, 2, 5, 14, 42, \dots$です。

## まだ足りないもの

この章のこれまでの各再帰は 1 つの引数に対して再帰され、事前にわかっているステップ数で $0$ まで実行されます。 2 つの引数を同時に処理する再帰 ($(m + 1, n + 1)$ の値が、2 番目の引数自体が関数の値である点で関数を呼び出す) は別の種類です。次のセクションでは、そのような入れ子になった再帰がクラスを離れる可能性があることを示します。

::: check chk:prec-course-of-values
1. フィボナッチ数 $h(y) = F_y$ に対して $\overline{h}(3)$ を書き込みます。最初はリストとして、次に $\operatorname{cons}$ を $0$ に 3 回適用します。
2. $y \ge 1$ に対して $h(0) = 1$ および $h(y) = h(0) + h(1) + \dots + h(y - 1)$ を定義します。 @eq:prec-course-of-values のステップ $g$ を書き込み、$h(4)$ を計算します。
3. $\operatorname{entry}(\overline{h}(x, y), i) = h(x, y - i)$ が $1 \le i \le y$ 専用なのはなぜですか? $i > y$ とは何ですか?
:::
