---
title: 教会の定理
---

1928 年、ヒルベルトとアッカーマンは、一次論理の文が有効かどうかを判断する方法を求め、それを数理論理学の主要な問題である *Entscheidungsproblem* と呼びました。 F2 は、**チャーチの定理** (@thm:henk-church) のような方法は存在しないと述べ、証明を本書に残しました。証明は機械の動作を文章として書きます。

## 文としての実行

$M$ を一方向マシンとし、セル $0, 1, 2, \dots$ と、セル $0$ で左に移動してヘッドをそこに維持します。 @thm:turm-one-way により、すべてのマシンに同じ入力で停止する一方向マシンが搭載されます。言語 $\mathcal{L}_M$ には、定数 $0$ と単項関数シンボル $S$ があります。各状態 $q$ および各テープ シンボル $a$ には、二項関係シンボル $\mathsf{Q}_q$ および $\mathsf{C}_a$ があります。意図した構造では、ユニバースは $\mathbb{N}$ で、$S$ は $n \mapsto n + 1$ です。そこで $\mathsf{Q}_q(t, x)$ は「$t$ ステップ後の状態は $q$ で、ヘッドはセル $x$ にあります」と述べ、$\mathsf{C}_a(t, x)$ は「$t$ ステップの後、セル $x$ は $a$ を保持します」と述べています。 $\bar{n}$ という数字は、F2 と同様に、$S$ を $n$ 回かけて $0$ に適用したものです。

入力 $w = a_0 \cdots a_{n - 1}$ の場合、文 $\sigma_w$ は $(\alpha \wedge \iota \wedge \rho) \to \eta$ となり、4 つの部分から構成されます。

1. $\alpha$ は、$S$ は単射的であり、$0$ ではないと言っています。
$$ \forall x \, \forall y \, (S(x) = S(y) \to x = y) \wedge \forall x \, \neg (S(x) = 0). $$
2. $\iota$ は開始を説明します: $\mathsf{Q}_{q_0}(0, 0)$、式 $\mathsf{C}_{a_j}(0, \bar{j})$ は $j < n$、
$$ \forall y \, (\neg (y = \bar{0}) \wedge \cdots \wedge \neg (y = \overline{n - 1}) \to \mathsf{C}_{\sqcup}(0, y)). $$
3. $\rho$ は、$M$ の各行に対する 1 つの式の積です。 $F(t, x)$ が、$x$ 以外のすべてのセルがそのシンボルを保持しているとします。
$$ F(t, x) = \forall y \, \Bigl( \neg (y = x) \to \bigwedge_{c} \bigl( \mathsf{C}_c(t, y) \to \mathsf{C}_c(S(t), y) \bigr) \Bigr), $$
テープ シンボルの上に $c$ を付けます。 $q, a \mapsto b, \mathrm{R}, p$ が与える行
$$ \forall t \, \forall x \, \bigl( \mathsf{Q}_q(t, x) \wedge \mathsf{C}_a(t, x) \to \mathsf{Q}_p(S(t), S(x)) \wedge \mathsf{C}_b(S(t), x) \wedge F(t, x) \bigr). $$
$q, a \mapsto b, \mathrm{L}, p$ が与える行
$$ \forall t \, \forall x \, \bigl( \mathsf{Q}_q(t, S(x)) \wedge \mathsf{C}_a(t, S(x)) \to \mathsf{Q}_p(S(t), x) \wedge \mathsf{C}_b(S(t), S(x)) \wedge F(t, S(x)) \bigr), $$
そして、セル $0$ の先頭の 2 番目の式は、ここに留まります。
$$ \forall t \, \bigl( \mathsf{Q}_q(t, 0) \wedge \mathsf{C}_a(t, 0) \to \mathsf{Q}_p(S(t), 0) \wedge \mathsf{C}_b(S(t), 0) \wedge F(t, 0) \bigr). $$
4. $\eta$ は、マシンがある時点で停止することを示しています。それは、$M$ に行がないペア $q, a$ 上の $\exists t \, \exists x \, \bigvee (\mathsf{Q}_q(t, x) \wedge \mathsf{C}_a(t, x))$ です。

これらの部分を書き出すことで、$M$ と $w$ から文 $\sigma_w$ が計算されます。 @fig:rice-tableau は、記述されている実行を、各時間の行を含むテーブルとして表示します。

::: figure fig:rice-tableau {fig=f5-rice-tableau width=1.0}
一方向マシンとして 2 つの状態を持つビジー ビーバーの実行をテーブルとして示します。行 $t$ は、$t$ ステップ後のセルを示し、状態が先頭に表示されます。意図した構造では、行 $t$ および列 $x$ のセルが $a$ を保持する場合は $\mathsf{C}_a(t, x)$ が保持され、先頭が状態 $q$ にある場合は $\mathsf{Q}_q(t, x)$ が保持されます。一方向マシンとして、セル $0$ で左に移動するとヘッドがそこに留まるため、$6$ ではなく $4$ ステップ後に停止します。矢印は、セル $0$ の先頭の $\rho$ の式が、$t = 2$ から $t = 3$ へのステップについて何を示しているかを示しています。行 $4$ には状態 $H$ には行がないため、$\eta$ が成立します。
:::

::: proposition prop:rice-tableau-sentence (Valid exactly when the machine halts) {lean="none: the proof needs a first order sentence that describes the runs of a machine, and it is long"}
$\sigma_w$ は、$w$ 上の $M$ の実行が停止したときにのみ有効です。
:::

::: proof
$T$ ステップの後に実行を停止します。 $q_t$、$\tau_t$、および $i_t$ を、$t$ ステップ後の状態、テープおよびヘッドとします。 $\alpha$、$\iota$、$\rho$を満たす$\mathcal{L}_M$の構造を$\mathfrak{A}$とする。 $\alpha$、$\bar{m}$、および $\bar{n}$ では、$m \ne n$ の場合、2 つの小さい方の帰納法により、$\mathfrak{A}$ で異なる値になります。 $t \le T$ の帰納法によって次のことを示します。
$$ \mathfrak{A} \models \mathsf{Q}_{q_t}(\bar{t}, \bar{i_t}) \quad \text{and} \quad \mathfrak{A} \models \mathsf{C}_{\tau_t(x)}(\bar{t}, \bar{x}) \text{ for every cell } x. $$
$t = 0$ の場合、$x \ge n$ の $\bar{x}$ の値は $\bar{0}, \dots, \overline{n - 1}$ の値と異なるため、これは $\iota$ になります。 $t$ から $t + 1$ へのステップでは、$M$ が使用する行の $\rho$ の式を、$t$ の $\bar{t}$ と先頭位置の数値に適用します。新しい状態と先頭、先頭の新しいシンボル、および $F$ と数値の個別の値を通じて、1 つおきのセルに古いシンボルが与えられます。 $t = T$ では、$q_T, \tau_T(i_T)$ のペアには行がないため、$\eta$ は $\bar{T}$ および $\bar{i_T}$ とともに成立します。したがって、すべての構造は $\sigma_w$ を満たします。

走りを止めないようにしましょう。ユニバース $\mathbb{N}$ で意図した構造を取得し、$\mathsf{Q}_q$ および $\mathsf{C}_a$ で実行を読み取ります。これは、$t$ ごとに続きます。 $\alpha$、$\iota$を満たします。これは、$\rho$ の各式を満たします。$\mathsf{Q}_q(t, x)$ と $\mathsf{C}_a(t, x)$ が成立する場合、$t$ ステップの後、マ​​シンはセル $x$ の $q$ にあり、$a$ を読み取り、$q, a$ の行はステップ $t + 1$ を記述します。マシンは行のないペアを満たさないため、$\eta$ は満たされません。したがって、$\sigma_w$ は false であり、無効です。
:::

::: theorem thm:rice-church (Church, Turing) {lean="none: the statement uses a numbering of first order sentences, which Mathlib does not have"}
$\mathcal{L}$ の有効な文の集合が決定不可能であり、$K$ がそれに m 還元可能であるような有限言語 $\mathcal{L}$ があります。これは@thm:henk-churchを証明します。
:::

::: proof
$M$ を、@thm:rice-pcp および @thm:turm-one-way のマシン $M_K$ からの $e \in K$ のときにちょうど $1^e$ で停止する一方向マシンとします。数値によって文がコード化されたマップ $e \mapsto \sigma_{1^e}$ は計算可能であり、@prop:rice-tableau-sentence によって $K$ が有限言語 $\mathcal{L}_M$ の有効な文に還元されます。
:::

この言語に必要なのは、二項関係記号、1 つの単項関数記号、および定数だけです。 1936 年にチャーチ自身が証明したのはラムダ計算であり、チューリングは同年に彼の機械を使って証明されました。

## 証拠とその探索

チャーチの定理は証明をチェックするのを難しくするものではありません。 @prop:henk-listable により、プログラムはすべての文字列に対してチェッカーを実行して、有効な文をリストします。与えられた証明をチェックするかどうかは決定可能であり、Lean などの証明アシスタントはまさにこれを行います。証拠を見つけるのは難しい部分です。 $\sigma$の証明を探すプログラムは、$\sigma$が有効なときは停止しますが、まだ停止していないときは、$\sigma$が無効なのか証明が長いのかわかりません。 @prop:henk-listable では、定理により、無効な文はリストできないことがわかります。第 8 章では、これら 2 種類のセットに名前を付けます。

::: check chk:rice-church
1. $\alpha$ に $\neg (S(x) = 0)$ が必要なのはなぜですか? $\alpha$ の残りの要素を満たす 1 つの要素を含む構造体を与えてください。
2. ビジービーバーの行$A, \sqcup \mapsto 1, \mathrm{R}, B$に$\rho$の式を書きます。
3. $F$ がなければ、停止したマシンに対して $\sigma_w$ は依然として有効でしょうか?そうでない場合でも、有効ではないのでしょうか?
:::
