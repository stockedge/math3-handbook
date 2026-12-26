---
title: 対角線の議論
---

これまでのところ、章の無限セットはそれぞれ数え可能です。 Is every infinite set countable? 1891 年にゲオルク カンターは、答えが [@cantor1891] ではないことを短い証明で示しました。 $0, 1, 1, 0, 1, 0, 0, \dots$ などの 0 と 1 のシーケンス、つまりそれぞれがオンまたはオフのスイッチの無限の行を取得します。カントールは、そのような配列をすべて含むリストは存在しないことを示しました。あなたが彼にどんなリストを与えても、彼はそれに載っていないシーケンスを構築します。

## 数えられない集合

::: definition def:uncountable (数えられない集合)
A set is **uncountable** if it is not countable.
:::

有限集合は可算であるため、不可算集合は無限です。 @prop:countable-iff-injection により、セット $A$ は、空ではなく、$\mathbb{N}$ から $A$ への関数が全射的でない場合、正確には数えられません。つまり、$A$ の要素の各リストには、いくつかの要素が欠落しています。 @cor:card-subset-countable により、不可算のサブセットを含むセットは不可算になります。

各 $x_k \in \{0, 1\}$ を持つすべてのシーケンス $x = (x_0, x_1, x_2, \dots)$ のセット、つまり、@sec:sequences-families のように、$\mathbb{N}$ から $\{0, 1\}$ までの関数のセットに対して、$\{0, 1\}^{\mathbb{N}}$ と書きます。

## 定理

::: theorem thm:cantor-diagonal (Cantor's diagonal argument)
0 と 1 のすべてのシーケンスの集合 $\{0, 1\}^{\mathbb{N}}$ は数えられません。
:::

::: proof
セットは空ではありません。 @prop:countable-iff-injection によって、関数 $f \colon \mathbb{N} \to \{0, 1\}^{\mathbb{N}}$ が全射的でないことを示すだけで十分です。 $f$ をそのような関数とし、シーケンス $f(k)$ を $(f(k)_0, f(k)_1, f(k)_2, \dots)$ として記述します。 Define a sequence $d$ by
$$ d_k = 1 - f(k)_k \qquad \text{for each } k \in \mathbb{N} . $$
したがって、$d_k$ は、$f(k)_k = 0$ の場合は 1、$f(k)_k = 1$ の場合は 0 になります。各 $k$ では、$d_k \neq f(k)_k$ 以降、シーケンス $d$ と $f(k)$ は $k$ の場所で異なります。したがって、各 $k$ の $d \neq f(k)$、および $d$ は、$f$ の値ではありません。 Hence $f$ is not surjective.
:::

::: lean thm:cantor-diagonal
:::

@fig:diagonal-table のように、リスト $f$ をテーブルとして書き込みます。 Row $k$ is the sequence $f(k)$.証明では、テーブルの対角線、エントリ $f(k)_k$ を読み取り、それぞれを反転します。反転した対角線は、行 0 の列 0、行 1 の列 1 などとは異なるため、テーブルの行ではありません。 This is the **diagonal argument**.この証明は、リスト $f$ が悪いとは言っていません。 it shows that every list misses something.

::: figure fig:diagonal-table {fig=f1-diagonal-table width=0.7}
対角線の議論。行 $k$ はシーケンス $f(k)$ で、網掛けのエントリは対角線を形成します。テーブルの下の行 $d$ は、各対角エントリを反転するため、$k$ ごとに、$d$ は列 $k$ の行 $k$ とは異なります。
:::

::: example ex:card-diagonal-compute (手動で斜めに)
リストが $f(0) = (0, 0, 0, 0, \dots)$、$f(1) = (1, 1, 1, 1, \dots)$、$f(2) = (0, 1, 0, 1, \dots)$、$f(3) = (1, 0, 0, 1, \dots)$ で始まるとします。対角のエントリは、$f(0)_0 = 0$、$f(1)_1 = 1$、$f(2)_2 = 0$、および $f(3)_3 = 1$ です。 The flipped diagonal begins $d = (1, 0, 1, 0, \dots)$. 2 つのシーケンスは 1 位と 3 位では一致しますが、2 位では $f(2)$ とは異なります。
:::

## Subsets of the natural numbers

$\mathbb{N}$ のサブセット $S$ は、0 と 1 のシーケンスで記述されます。$S$ の要素の場所には 1 を置き、その他の場所には 0 を置きます。このシーケンスは $S$ の **インジケーター関数** です。
$$ \chi_S(n) = \begin{cases} 1 & \text{if } n \in S, \\ 0 & \text{if } n \notin S. \end{cases} $$
たとえば、偶数のセットにはインジケーター $(1, 0, 1, 0, 1, \dots)$ があり、空のセットには $(0, 0, 0, \dots)$ があります。

::: corollary cor:card-power-nat-uncountable (自然数の部分集合)
関数 $S \mapsto \chi_S$ は、$\mathcal{P}(\mathbb{N})$ から $\{0, 1\}^{\mathbb{N}}$ への全単射です。したがって、$\mathcal{P}(\mathbb{N})$ は不可算です。
:::

::: proof
逆関数は、シーケンス $x$ をセット $\{n \in \mathbb{N} \mid x_n = 1\}$ に送信します。 $\chi_S$の1の位の集合は$S$、$\{n \mid x_n = 1\}$のインジケーターは$x$となります。したがって、2 つの関数は互いに逆関数であり、$\mathcal{P}(\mathbb{N}) \approx \{0, 1\}^{\mathbb{N}}$ となります。 $\mathcal{P}(\mathbb{N})$ が可算であれば、$\{0, 1\}^{\mathbb{N}}$ も可算となり、@thm:cantor-diagonal と矛盾します。
:::

集合の言語では、対角引数は次のようになります。$\mathbb{N}$ のサブセットのリスト $S_0, S_1, S_2, \dots$ の場合、集合 $D = \{k \in \mathbb{N} \mid k \notin S_k\}$ は要素 $k$ で各 $S_k$ と異なります。次のセクションでは、$\mathbb{N}$ の代わりにこの形式を任意のセットに使用します。

## 実際の数字

各シーケンス $x \in \{0, 1\}^{\mathbb{N}}$ は、10 進表記の実数 $0.x_0 x_1 x_2 \dots$ を表し、すべての桁が 0 または 1 である $[0, 1)$ の数値を与えます。2 つの異なるシーケンスは、異なる数値を与えます。 2 つの小数点展開を持つ数値のみ、$0.0999\dots = 0.1$ のように、9 の連続で終わる 1 つの展開があり、これらのシーケンスには 9 がありません。 N1, Chapter 1 proves these facts about decimals.したがって、$\{0, 1\}^{\mathbb{N}}$ から $[0, 1)$ への関数は単射関数です。

::: example ex:card-reals-uncountable (The real numbers are uncountable)
$[0, 1)$ が可算であれば、射出 $g \colon [0, 1) \to \mathbb{N}$ が存在します。上記の注入と組み合わせると、$\{0, 1\}^{\mathbb{N}}$ から $\mathbb{N}$ への注入が行われるため、$\{0, 1\}^{\mathbb{N}}$ は可算になりますが、これは誤りです。したがって、$[0, 1)$ は数えられず、それを含む $\mathbb{R}$ も同様です。 N1、第 1 章では、入れ子区間による 2 番目の証明を示します。
:::

$\mathbb{Q}$ は可算ですが、$\mathbb{R}$ は可算できないため、ほとんどの実数は無理数 (@exr:card-irrationals-uncountable) になります。そして、有限テキストのセットは可算 (@sec:unions-products) であるため、ほとんどの実数には有限の記述がまったくありません。名前を付けたり計算したりできる各数値は、数えられるほど多くの数値のうちの 1 つです。

::: pitfall pit:card-diagonal-rationals
引数を、10 進数で記述された $[0, 1)$ の有理数のリスト $r_0, r_1, r_2, \dots$ に適用します。$r_k$ の桁 $k$ を変更します。 You get a real number that is not on the list.これは矛盾ではありません。新しい数値は有理数ではないため、有理数のリストに含める必要はありません。対角線の引数は、必要なセットの一部の要素がリストに欠落していることを示します。新しいオブジェクトがそのセットに属していることを確認する必要があります。
:::

::: pitfall pit:card-diagonal-nines
10 進数すべてを使用すると、「対角の各桁を変更する」というルールが失敗する可能性があります。新しい数字が 9 で終わる場合、新しい数字にはリストにある 2 番目の拡張が含まれる可能性があります。たとえば、$0.1999\dots$ と $0.2000\dots$ は同じ番号です。 0 または 9 ではない 2 つの数字から新しい数字を選択します。たとえば、対角の数字が 5 でない場合は $d_k = 5$、5 の場合は $d_k = 4$ となります。私たちの証明では数字の 0 と 1 のみを使用するため、この問題は回避されます。
:::

::: check chk:card-diagonal
1. リストは $f(0) = (1, 1, 0, 0, \dots)$、$f(1) = (0, 0, 0, 0, \dots)$、$f(2) = (1, 0, 1, 1, \dots)$ で始まります。 $d$ の最初の 3 項を与えてください。
2. 3 の倍数の集合の指標を第 7 項まで書きます。
3. ある場所から0になる0と1のすべてのシーケンスの集合は可算ですか? @sec:unions-productsを使用してください。
:::
