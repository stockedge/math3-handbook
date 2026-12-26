---
title: 「λ定義可能な関数」
---

このセクションでは、λ 項が数値に対して計算する関数が部分再帰関数であることを証明します。タプル $n = (n_1, \dots, n_k)$ の場合、$F c_{n_1} \cdots c_{n_k}$ に対して $F c_n$ と書きます。

::: definition def:lcalc-definable (λ定義可能な関数)
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は、すべての $n \in \mathbb{N}^k$ に対して次のような閉じた項 $F$ がある場合に **λ 定義可能** です。

1. $f(n) = m$の場合は$F c_n =_\beta c_m$。
2. $f(n)$ が未定義の場合、$F c_n$ には β 正規形がありません。
:::

::: lean def:lcalc-definable
:::

$\lambda x_1 \cdots x_j.\, (\lambda u.\, M) N R_1 \cdots R_l$ の *head redex* は $(\lambda u.\, M) N$ です。これは左端の最も外側のレデックスであり、別のレデックスを踏むと、先頭のレデックスが残ります。

::: lemma lem:lcalc-head (Head steps) {lean="none: the proof is long and is left to a later pass"}
$P \twoheadrightarrow_\beta \lambda x y.\, y$ の場合、通常の順序では $P A B$ から $B$ になります。
:::

::: proof
標準的な削減を $P$ から $\lambda x y.\, y$ にします。各ステップでは、ヘッド redex が存在する間はそれを縮小します。そうでない場合、その redex は最後まで残り、$\lambda x y.\, y$ には redex がありません。項 $\lambda x_1 \cdots x_j.\, z R_1 \cdots R_l$ は、同じ形状の項のみに帰着します。したがって、先頭のステップは $P$ から $\lambda x y.\, y$ になります。

ヘッド ステップが $P$ から $\lambda x_1 \cdots x_j.\, x_j$ にかかる場合、ステップ数と $j$ に関する帰納法により、ヘッド ステップは $P A_1 \cdots A_j$ から $A_j$ にかかることがわかります。ステップなしの場合、$j$ ヘッドステップは $A_j$ になります。 $P$ が抽象化でない場合、そのヘッド リデックスは $P A_1 \cdots A_j$ のリデックスになります。 $P = \lambda x_1.\, P_1$ の場合、$P A_1 \cdots A_j$ は $P_1[A_1/x_1]\, A_2 \cdots A_j$ に進みます。 $P_1$ の各ヘッド ステップは、@prop:lcalc-substitution によって $P_1[A_1/x_1]$ のヘッド ステップを与えるため、帰納法が適用されます。通常の順序では先頭のステップが実行され、これが補題を証明します。
:::

::: proposition prop:lcalc-recursive-definable (Recursive functions are λ-definable) {lean="none: the proof needs the arithmetic on numerals and the predecessor, which this library has not stated yet"}
すべての部分再帰関数は λ 定義可能です。
:::

::: proof
*ステップ 1: 原始帰納関数。* @def:prec-primitive-recursive の帰納法により、各原始帰納 $f$ には、すべての $n$ に対して $F c_n =_\beta c_{f(n)}$ を持つ閉項 $F$ があることを証明します。ゼロ機能は$\lambda x.\, c_0$、後継は$\mathsf{succ}$、$\operatorname{proj}^k_i$は$\lambda x_1 \cdots x_k.\, x_i$です。構成 $g \circ (f_1, \dots, f_l)$ の場合は、$\lambda x.\, G (F_1 x) \cdots (F_l x)$ を使用し、$x$ は $x_1, \dots, x_k$ を表します。 $h(x, 0) = f(x)$ および $h(x, y + 1) = g(x, y, h(x, y))$ によって与えられる $h$ の場合、先行するものと同様にペアで反復します。
$$ H = \lambda x y.\, \mathsf{snd}\, \bigl( y\, (\lambda p.\, \mathsf{pair}\, (\mathsf{succ}\, (\mathsf{fst}\, p))\, (G x (\mathsf{fst}\, p) (\mathsf{snd}\, p)))\, (\mathsf{pair}\, c_0 (F x)) \bigr). $$
$y$ の帰納法により、$y$ 回適用される反復は $\mathsf{pair}\, c_y\, c_{h(x, y)}$ にβ等しいため、$H c_x c_y =_\beta c_{h(x, y)}$ になります。 $x$ と $h(0) = a$ がない場合は、$F x$ に $c_a$ を入れます。

*ステップ 2: 1 回の検索。* $f$ を部分帰納的とします。 @prop:murec-one-mu には、プリミティブ再帰 $g$ および $u$ と $f(x) \simeq u(\mu s \, [\, g(x, s) = 0 \,])$ があります。 $G$ と $U$ をステップ 1 の項とし、次のようにします。
$$ Q_x = \lambda h s.\, \mathsf{if}\, (\mathsf{iszero}\, (G x s))\, (U s)\, (h\, (\mathsf{succ}\, s)), \qquad F = \lambda x.\, \Theta\, Q_x\, c_0, $$ {#eq:lcalc-search}
@prop:lcalc-y-combinatorの$\Theta$と。 @prop:lcalc-y-combinator、$\Theta Q_x S =_\beta \mathsf{if}\, (\mathsf{iszero}\, (G x S))\, (U S)\, (\Theta Q_x (\mathsf{succ}\, S))$ による。 $s_0$ が $g(x, s) = 0$ を伴う最小の $s$ である場合、$s \le s_0$、$F c_x =_\beta \Theta Q_x c_s$、および $F c_x =_\beta U c_{s_0} =_\beta c_{f(x)}$ の帰納法によります。

そのような $s$ がない場合は、$\Theta Q_x S$ から $S =_\beta c_s$ と通常の順序に従います。そのヘッドステップは$\Theta$、$Q_x$、$\mathsf{if}$、$\mathsf{iszero}$と展開し、$P = G x S\, (\lambda z.\, \mathsf{false})\, \mathsf{true}$を経て$P\, (U S)\, (\Theta Q_x (\mathsf{succ}\, S))$に達します。 @thm:lcalc-unique-normal-form のパート 3 で $g(x, s) \ne 0$、$P \twoheadrightarrow_\beta \mathsf{false}$ となるため、通常の順序は @lem:lcalc-head で $\Theta Q_x (\mathsf{succ}\, S)$ となります。終わりがないので、$F c_x$ には @thm:lcalc-standardization による通常の形式はありません。
:::

::: theorem thm:lcalc-equivalence (λ-definable equals partial recursive) {lean="none: the proof needs that recursive functions are lambda definable and a coding of terms, which this library has not stated yet"}
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は、部分帰納的である場合に限り、λ 定義可能です。したがって、λ 定義可能な関数は第 1 章の計算可能な関数です。
:::

::: proof
一方向は@prop:lcalc-recursive-definableです。もう 1 つは、$F$ で $f$ を定義します。 @prop:prec-coding のシーケンス コードでブルーイン用語をコード化します。インデックス $i$ は $\operatorname{code}(0, i)$、$\lambda M$ は $\operatorname{code}(1, \ulcorner M \urcorner)$、$M N$ は $\operatorname{code}(2, \ulcorner M \urcorner, \ulcorner N \urcorner)$ です。部品のコードが小さいため、正規順序ステップ、正規形のテスト、および $n \mapsto \ulcorner c_n \urcorner$ は、値の過程再帰 (@prop:prec-course-of-values) による原始帰納的です。バインダーの下では、置換により、置換されるインデックスの深さ $k$ が増加します。したがって、固定パラメータとして $N$ を使用して、すべての $k \le \ulcorner M \urcorner$ の結果のリストを一度に計算します。詳細は省きます。

$r(n, s)$ を、$s$ の正規順序ステップの後に $F c_n$ から到達した項のコード、またはそれより早く到達した場合は正規形のコードとする。これは、$s$ での原始帰納による原始帰納です。限定検索で $z = \ulcorner c_m \urcorner$ が見つかった場合は $\operatorname{val}(z)$ を数値 $m$ とし、それ以外の場合は $0$ とします。それから
$$ f(n) \simeq \operatorname{val}\bigl( r(n, \mu s \, [\, r(n, s) \text{ is in normal form} \,]) \bigr). $$
$f(n) = m$ の場合、通常の順序は $c_m$ に達し、そこで検索が停止します。 $f(n)$ が未定義の場合、$F c_n$ には正規形がなく、検索は停止しません。 @thm:murec-equivalence により、これらの関数は計算可能になります。
:::

定理は @fig:lcalc-opening を完成させます。

::: check chk:lcalc-equivalence
1. 1 つの引数の空関数を λ 定義する閉じた項を与えます。
2. $h(x, 0) = x$ と $h(x, y + 1) = h(x, y) + 1$ について、ステップ 1 の用語 $H$ を書き、それがどの関数を定義しているかを言います。
:::
