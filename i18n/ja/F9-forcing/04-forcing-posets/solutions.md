---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fpos-opening
1. いいえ、$p_3$ という作品では、$b$ には 0 があり、1 と 2 は含まれていないと書かれています。これはすべて、$a_5$ にも当てはまります。拡張機能 $p_3 \cup \{(3, 1)\}$ は、$3 \notin a_5$ 以来の需要を満たしています。もう1つは$p_3 \cup \{(5, 0)\}$です。
2. 1 つ目は要求ではありません。$5 \in b$ を持つ作品には、それを満たす拡張子がありません。 2 番目はデマンドです。各ピースには 5 の倍数の空きが残るためです。 3つ目も要望です。与えられた駒に対して、大きな $m$ を取り、$m$ より小さいすべての空き番号、$b$ の場合は偶数番号、$b$ の場合は奇数番号を決定します。 $m$ が十分に大きい場合、偶数が勝ちます。
3. $n \in \omega$ とし、$D$ を素数 $q \ge n$ に対する $p$ と $p(q) = 1$ の集合とする。各ピースは有限の数だけを決定するため、いくつかの素数 $q \ge n$ は無料で、$D$ は需要です。 $M$ で定義できるため、$M$ にあります。したがって、$b$ には素数 $q \ge n$ が含まれます。これは各 $n$ に当てはまります。
:::

::: answer chk:fpos-posets
1. $p$ と $q$ は互換性があり、最大共通拡張子は $\{(0, 1), (3, 0), (5, 1)\}$ です。 $p$ および $r$ は $\{(0, 1), (3, 0), (5, 0)\}$ と互換性があります。 $q$ と $r$ は、5 の位があるため互換性がありません。
2. 4 つの要素を含む条件には拡張がないため、密ではありません。それは predense です。要素が 3 つまでの条件はちょうど 3 つの拡張を持ち、より大きな条件は 1 つの要素を 3 つ拡張します。下向きのクロージャーは$\{p : |p| \ge 3\}$です。
3. $m < n$ にしましょう。シーケンス $0^m 1$ と $0^n 1$ は、$m$ の場所で異なるため、互換性がありません。 $s$ を任意のシーケンスとします。 $s = 0^n$ の場合、$s$ は $0^n 1$ の最初の部分です。そうでない場合は、$k$ を $s$ の最初の 1 の前にあるゼロの数とします。 $0^k 1$ は $s$ の初期部分です。したがって、$s$ はセットのメンバーと互換性があります。
4. $b$ を無限大とします。 $b \cap X$ が無限大の場合、セット内の $b$ の拡張です。そうでない場合、$b \setminus X$ は無限であり、セット内にあります。だからセットは濃い。 $a$ のサブセットが $a$ のプロパティを保持しているため、これはオープンです。
:::

::: answer chk:fpos-generic
1. フィルターは9個あります。ここではフィルター $G$ は有限であるため、すべてのメンバーの共通拡張子 $p$ と $G = \{q : p \le q\}$ が含まれます。 9 つの条件のそれぞれが異なるフィルターを提供します。 2 つの値を持つ 4 つの条件は、密なセットを形成します。したがって、汎用フィルターにはそれらの 1 つが含まれており、これら 4 つのフィルターはすべての密なセットを満たします。汎用フィルターは 4 つあります。
2. どちらの質問にもはい。セット $\{p : |p| \ge 1000\}$ は密であり、$M$ 内にあるため、少なくとも 1000 個の要素を持つ $q \in G$ が存在します。ちょうど 1000 個の要素を持つ $q$ のサブセットは $q$ よりも弱いため、$G$ になります。値が 1 である場所が 1000 個連続する条件も、$M$ で密なセットを形成します。
3. $G \cap D$ が有限であると仮定します。次に、すべての $d \in G \cap D$ に対して $r \le d$ を含む $r \in G$ があります。 $D' = \{d \in D : r \not\le d\}$にしましょう。このセットには$M$と$G \cap D' = \emptyset$があります。 $D'$ が密であることを示しますが、これは矛盾しています。 $p \in \mathbb{P}$、$q_1, q_2$ を $p$ の互換性のない拡張子とし、$d_1, d_2 \in D$ を $d_1 \le q_1$ および $d_2 \le q_2$ とします。 $r \le d_1$ および $r \le d_2$ の場合、$r$ は $q_1$ および $q_2$ の共通拡張子です。これは不可能なので、$D'$ には $d_1$ または $d_2$ が入ります。
:::

::: answer chk:fpos-what-it-does
1. 各 $N$ について、一部の $n \ge N$ に対する $p$ と $p(n) = p(n + 1) = p(n + 2)$ の条件のセットが $M$ にあります。これは密です。$\operatorname{dom}(p)$ のすべての要素より大きい $n \ge N$ を取得し、3 つの等しい値を加算します。したがって、各 $N$ にはそのような $n \ge N$ があります。
2. $\alpha < \lambda$ にしましょう。続いて$\alpha + 1 < \lambda$。一部の $n$ に対する $p$ と $p(n) = \alpha$ および $p(n + 1) = \alpha + 1$ のセットは $M$ にあり、$\operatorname{dom}(p)$ のすべての要素より大きい $n$ を選択できるため、密度が高くなります。
3. $N \in \omega$ にしましょう。 $n \ge N$の一部の$p$と$p(\alpha, n) = p(\beta, n)$のセットは$M$にあります。これは密です。$p$ が何も決定しない列 $n \ge N$ を取得し、2 つの等しい値を加算します。
4. いいえ。@prop:fpos-equivalent のパート 3 により、$G$ は $M$ で設定された各プリデンスを満たします。
:::

::: answer chk:fpos-baire
1. $U_D$ は、少なくとも 1 つの値 1 を持つすべての $x$ のセットです。これは、定数シーケンス 0 のない $2^\omega$ です。$D$ は predense なので、密です。 (集合 $D$ も密です。空いている場所に値 1 を追加できます。)
2. $D = \{p : p(k) \ne a(k) \text{ for some } k \in \operatorname{dom}(p)\}$のセットです。 $x \ne a$ の場合、$x$ の短い部分が $D$ にあります。そして、$a$は$p \in D$の$N_p$にはありません。
3. はい。関数 $p = \{(0, 1), (1, 5), (2, 6)\}$ は厳密に増加しているため、@thm:fpos-back-and-forth のパート 3 と $A = B = \mathbb{Q}$ は同型を示します。 2 番目のマップ $0 < 1$ は存在しませんが、値は 1 と 0 です。
:::

::: answer chk:fpos-completion
1. 最初のセットは、クロージャが $[0, 1] \cup [2, 3]$ であるため、通常のオープンです。 $\mathbb{R} \setminus \{0\}$ のクロージャは $\mathbb{R}$ なので、$\neg \neg U = \mathbb{R}$ になります。 3セット目は$\neg \neg U = (0, 2) \cup (3, 4)$。
2. 通常のオープン セットは、$\emptyset$、$\{a\}$、$\{b\}$、$\mathbb{P}$ です。代数には 4 つの要素があり、原子は $e(a) = \{a\}$ と $e(b) = \{b\}$ です。
3. $b = \bigvee \{e(d) : d \in D\}$ にしましょう。次に、$\neg b \ne 0$ の場合に限り、つまり、一部の $p$ が $e(p) \le \neg b$ の場合に限り、$b \ne 1$ になります。これは$e(p) \wedge b = 0$となります。無限結合の法則によれば、すべての $d \in D$ に対する $e(p) \wedge e(d) = 0$、つまりすべての $d \in D$ に対する $p \perp d$ と同じになります。 $D$ が predense でない場合にのみ、そのような $p$ が存在します。
4. @thm:fpos-completion のパート 2 では、$e(a) \le e(b)$ は、無限の $c \subseteq a$ ごとに $c \cap b$ が無限であると述べています。 $a \setminus b$ が有限である場合、これは真です。 $a \setminus b$ が無限大の場合、$c = a \setminus b$ では失敗します。
:::

::: answer chk:fpos-embeddings
1. 1 つは $q \restriction E = \{(0, 1), (4, 0)\}$、もう 1 つは $\{(0, 1), (2, 0), (4, 0)\}$ です。リダクションの各拡張はリダクションです。
2. $j(0, 0, 2) = 11001$。 $0101 = 0^1\, 1\, 0^1\, 1$ から $s = (1, 1)$ が得られます。関数 $\omega \to \omega$ は、無限に多くの 1 を持つシーケンスを与えます。したがって、有限個の数だけを持つシーケンスは欠落します。
3. $q \in \mathbb{Q}$ とし、$p \in \mathbb{P}$ を $i(p) \le q$ とします。 $r$ と $r'$ を $p$ の互換性のない拡張子とします。その場合、$i(r)$ と $i(r')$ は互換性がなく、両方とも $i(p) \le q$ より下になります。
:::

::: answer chk:fpos-homogeneous
1. 共通の場所は 1 と 4 です。場所 1 では、自己同型は値 1 と 0 を交換します。場所 4 では両方の値が 0 であるため、そこでは何も変化しません。 $i(p) = \{(0, 1), (1, 0), (4, 0)\}$ と $i(q) = \{(1, 1), (4, 0), (5, 1)\}$ が得られます。これで、$i(p) \cup q$ が条件になります。
2. はい。互換性のないペアは $a, b$ のみです。 $a$ と $b$ を交換する写像は自己同型であり、$a$ を $b$ に送信します。
3. 1つ目は不変です。まさに、$2^{|p|}$ 条件は $p$ より弱いか、$p$ に等しく、自己同型によりこの数値が維持されます。 2 番目は不変ではありません。0 と 1 の位置の交換は自己同型であり、$\{(0, 0)\}$ を $\{(1, 0)\}$ に送信します。
:::

::: answer chk:fpos-computing
1. $19 = 2 \cdot 9 + 0 \cdot 3 + 1$。したがって、0 の値は 0、場所 1 は空き、2 の値は 1 です。条件は $\{(0, 0), (2, 1)\}$ です。条件 $\{(0, 1), (2, 0)\}$ の番号は $2 \cdot 1 + 1 \cdot 9 = 11$ です。
2. $n(\mathbb{1}) = \emptyset$、$n(a) = \{b\}$、$n(b) = \{a\}$。交差点は、$\mathbb{P}$ (セットなし)、$\emptyset$、$\{b\}$、および $\{a\}$ です。これらは通常の 4 つのオープン セットです。
3. $p_{k - 1}$ の拡張子が $D_k$ にない場合、ステップ 2 の検索では無限に多くの条件が実行され、何も見つかりません。
:::

## 演習

::: solution exr:fpos-fn32-size
3 つの場所のそれぞれに、値なし、値 0、または値 1 の 3 つのケースがあります。つまり、$3^3 = 27$ 条件があります。 $\operatorname{Fn}(n, k)$ には、$n$ の場所ごとに $k + 1$ のケースがあるため、$(k + 1)^n$ の条件になります。
:::

::: solution exr:fpos-no-meet
$\mathbb{P} = \{\mathbb{1}, a, b, c, d\}$ とします。ここで、$c$ と $d$ は両方とも $a$ よりも下で、$b$ よりも下であり、$\mathbb{1}$ 以外に比較できるものはありません。 $a$ と $b$ の一般的な拡張子は、$c$ と $d$ です。どちらも他方より下ではないので、どちらが優れているということはありません。
:::

::: solution exr:fpos-even-size
$p$を条件とします。 $|p|$ が偶数の場合、$p$ がセットに含まれます。 $|p|$ が奇数の場合は、空いている場所に値を追加し、偶数の要素を持つ拡張子を取得します。だからセットは濃い。オープンされていません: $\emptyset$ はセット内にありますが、その拡張子 $\{(0, 0)\}$ はありません。
:::

::: solution exr:fpos-minimal-conditions
$D$ を高密度、$m$ を最小とする。一部の $d \in D$ は $m$ を拡張するため、$d = m$ と $m \in D$ になります。

$p \in \mathbb{P}$ にしましょう。 $p$ が最小でない場合は、拡張子 $p_1 \ne p$ を取得します。 $p_1$ が最小でない場合は、拡張子 $p_2 \ne p_1$ などを取得します。どの条件も 2 回来ることはできません。$p_i = p_j$ と $i < j$ の場合、次に $p_j \le p_{i + 1} \le p_i = p_j$、つまり $p_{i + 1} = p_i$ が選択に反します。 $\mathbb{P}$ は有限であるため、$p$ より下の最小条件に到達します。
:::

::: solution exr:fpos-minimal
*その 1.* セット $G = \{q : p \le q\}$ には $\mathbb{1}$ が含まれており、上向きに閉じられています。 2 つのメンバーには共通の拡張子 $p \in G$ が付いています。 $D$ が密な場合、一部の $d \in D$ は $p$ を拡張します。つまり、$d = p$、および$p \in G \cap D$です。

*パート 2.* $G$ を、$p$ と互換性のあるすべての $q$ のセットとします。 $\mathbb{1}$が入っており、上向きに閉じられています。 $q, q' \in G$にしましょう。 $p$ と $q$ の共通拡張子 $r$ と、$p$ と $q'$ の共通拡張子 $r'$ を考えます。 $r$ と $r'$ は両方とも $p$ を拡張するため、仮説によれば、共通の拡張子 $s$ があります。次に、$s \le p$、つまり $s \in G$、$s$ は、$q$ と $q'$ を拡張します。 $D$ が密な場合、一部の $d \in D$ は $p$ および $d \in G$ を拡張します。
:::

::: solution exr:fpos-no-full-generic
$G$ をフィルターとします。そのメンバーはペアごとに互換性があるため、$g = \bigcup G$ は関数です。ある $n$ で $g$ に値がない場合、$G$ は密集合 $\{p : n \in \operatorname{dom}(p)\}$ を見逃します。 $g$が$n$ごとに値を持つ場合、$D$をどこかの$g$と異なる条件の集合とする。 @ex:fpos-dense は密であり、$G$ の各メンバーは $g$ の一部であるため、$G$ は見逃します。
:::

::: solution exr:fpos-values-on-set
セットは$J$です。 $j \in J$ の場合は $D_j = \{p : p(n) = j \text{ for some } n \in A \cap \operatorname{dom}(p)\}$ にします。 $A \in M$以来、$M$にあります。これは密です。$A$ は無限で、$p$ は有限であるため、一部の $n \in A$ は空きです。したがって、$G$ は $D_j$ と一致し、$g$ は $A$ の値 $j$ をとります。

$A \notin M$ の場合は失敗する可能性があります。 $j_0 \in J$ を修正し、$A = \{n : g(n) = j_0\}$ にします。このセットは無限です。各 $N$ の最初の部分、セット $\omega \setminus N \in M$ では、$g(n) = j_0$ を含む $n \ge N$ が得られます。しかし、$\{g(n) : n \in A\} = \{j_0\} \ne J$。最初の部分では、この $A$ は $M$ にはありません。
:::

::: solution exr:fpos-infinitely-often
$k, N \in \omega$ にしましょう。一部の $n \ge N$ が空いているため、一部の $n \ge N$ に対する $p(n) = k$ を含む条件 $p$ のセットは $M$ であり、密です。したがって、一部の $n \ge N$ の場合は $g(n) = k$ になります。 $N$ は任意の数値であるため、$g$ は値 $k$ を無限に頻繁に取得します。

$f \in M$ にしましょう。一部の $n \ge N$ の $p$ と $p(n) > f(n)$ のセットは、$f \in M$ 以降、$M$ にあります。これは密です。空き $n \ge N$ を取得し、値 $f(n) + 1$ を追加します。したがって、各 $N$ には、$g(n) > f(n)$ を含む $n \ge N$ があります。
:::

::: solution exr:fpos-regular-union
$(0, 1)$と$(1, 2)$は通常営業です。 @fig:fpos-regular-open の例が示すように、それらの結合はそうではありません。結合は $\neg \neg \bigl( (0, 1) \cup (1, 2) \bigr) = (0, 2)$ です。

$U$ が密で開いている場合は、$\operatorname{int} \overline{U} = \operatorname{int} \mathbb{R} = \mathbb{R}$。したがって、$\mathbb{R}$ は、通常オープンである唯一の密なオープン セットです。
:::

::: solution exr:fpos-separative-quotient
*パート 1.* $p$ の各拡張子は $p$ と互換性があるため、$p \preceq p$ になります。 $p \preceq q \preceq q'$ と $r \le p$ にしましょう。次に、$r$ と $q$ は共通の拡張子 $t$ を持ちます。 $t \le q$ 以降、条件 $t$ と $q'$ は共通の拡張子 $u$ を持ちます。現在は $u \le t \le r$ なので、$r$ は $q'$ と互換性があります。 $p \le q$ の場合、$p$ の各拡張子は $q$ の拡張子となるため、$q$ と互換性があります。

*その 2.* パート 1 により、$\approx$ は同値関係になります。 $p$ のクラスには $[p]$ と書きます。 $\preceq$ は推移的であるため、関係 $[p] \le [q] \iff p \preceq q$ は、クラス内の $p$ および $q$ の選択には依存しません。帰納的かつ推移的であり、$[\mathbb{1}]$ が最大クラスです。

私たちは、$p \perp q$ の場合に限り、$[p] \perp [q]$ であると主張します。 $r$ が $p$ および $q$ の共通拡張子である場合、$[r]$ は $[p]$ および $[q]$ の共通拡張子です。ここで、$s \preceq p$ と $s \preceq q$ とします。 $s$ はそれ自体を拡張するため、$s$ と $p$ には共通の拡張子 $t$ があります。 $t \le s$ と同様に、条件 $t$ と $q$ は共通の拡張子 $u$ を持ちます。つまり、$u \le p$と$u \le q$です。

$[p] \not\le [q]$ にしましょう。その場合、一部の $r \le p$ は $q$ と互換性がありません。したがって、主張によれば、$[r] \le [p]$、および $[r] \perp [q]$。これは、商が分離可能であることを示しています。

*パート 3.* マップはパート 1 による順序とクレームによる非互換性を維持します。各クラスは値であるため、$[q]$ ごとに、$[r] \le [q]$ を含む $r$ が存在します (たとえば、$r = q$)。
:::

::: solution exr:fpos-same-completion
$\mathbb{P}$ を 2 つのポーズセットのうちの 1 つとします。それは可算であり、原子はありません。 @thm:fpos-countable-atomless によって、密な埋め込み $j: \omega^{<\omega} \to \mathbb{P}$ が存在します。 $e: \mathbb{P} \to \operatorname{RO}(\mathbb{P})^+$ を @thm:fpos-completion のマップとする。 $f = e \circ j$ の 3 つのプロパティを確認します。

- $s \le t$ の場合は、$j(s) \le j(t)$ と $f(s) \le f(t)$。
- $s \perp t$ の場合は、$j(s) \perp j(t)$ と $f(s) \wedge f(t) = 0$。
- $b \ne 0$ には、$e(p) \le b$ を備えた $p$ があり、$j(s) \le p$ を備えた $s$ があります。つまり$f(s) \le b$。

@thm:fpos-completion のパート 3 により、$\operatorname{RO}(\omega^{<\omega})$ は $\operatorname{RO}(\mathbb{P})$ と同型になります。したがって、両方のポーズセットは、$\operatorname{RO}(\omega^{<\omega})$ と同型の補完を持ちます。この証明は、可算な原子のないポーズごとに機能します。
:::

::: solution exr:fpos-tree-branch
$G$ の 2 つのメンバーは互換性があるため、一方はもう一方の初期部分になります。したがって、$x = \bigcup G$ は 1 つのシーケンスです。

*無限です* $s \in T$ とします。 $s$ の 2 つの互換性のない拡張機能のうち、少なくとも 1 つは $s$ とは異なるため、長くなっています。これを繰り返すと、任意の長さの延長が得られます。したがって、セット $\{s \in T : s \text{ has length at least } n\}$ は密です。 $M$にはあり、$G$は$n$ごとに満たします。これは、$x \restriction n$ が $T$ のメンバーの初期部分であるため、$x \restriction n \in T$ であることも示しています。

*新品です* $x \in M$ とする。次に、$x$ の初期部分ではないすべての $s \in T$ の集合 $D$ が $M$ にあります。シーケンスの 2 つの互換性のない拡張が両方とも $x$ の最初の部分ではないため、これは高密度です。つまり、$G$ には $D$ のメンバーがいます。ただし、$G$ の各メンバーは $x$ の初期部分です。
:::

::: solution exr:fpos-almost-disjoint
$\omega$ から $2^{<\omega}$ への全単射は、無限セットから無限セットに運ばれるため、$2^{<\omega}$ の無限サブセットを扱うことができます。 $x \in 2^\omega$ の場合は $A_x = \{x \restriction n : n \in \omega\}$ にします。これはブランチ $x$ 上のノードのセットであり、無限です。 $x \ne y$ とし、$m$ を $x(m) \ne y(m)$ で 1 位とします。 $A_x \cap A_y$ のシーケンスの長さは最大 $m$ です。したがって、$A_x \cap A_y$ は有限であり、$A_x \perp A_y$ です。セット $\{A_x : x \in 2^\omega\}$ は、$2^{\aleph_0} = \mathfrak{c}$ 要素を持つアンチチェーンです。
:::

::: solution exr:fpos-countable-dense-subset
$B = \operatorname{RO}(\mathbb{P})$ にしましょう。 $b \in B^+$ には、$e(r) \le b$ を備えた $r \in \mathbb{P}$ があり、$d \le r$ を備えた $d \in D$ があります。つまり$e(d) \le b$。

*原子。* $S$ を $B$ の原子の集合とする。アトム $b$ の場合、一部の $d \in D$ に対して $b = e(d)$ が得られます。したがって、$S$ は可算です。 $c = \bigvee S$にしましょう。 $u \in B^+$の場合は$B_u = \{b \in B : b \le u\}$とします。これは、最大の要素 $u$ と補数 $u \wedge \neg b$ を含む完全なブール代数です。 $c \ne 0$ および $\neg c \ne 0$ の場合、マップ $b \mapsto (b \wedge c, b \wedge \neg c)$ は、$B$ から $B_c \times B_{\neg c}$ への同型写像であり、その逆は $(x, y) \mapsto x \vee y$ です。 $\neg c = 0$の場合は$B = B_c$。 $c = 0$の場合は$B = B_{\neg c}$。

*$c$の下の部分。* $c \ne 0$としましょう。 $b \le c$ を $\{s \in S : s \le b\}$ に、$T \subseteq S$ を $\bigvee T$ に送信します。どちらのマップも順序を維持しています。無限結合の法則により、$s$ はアトムであるため、$b = b \wedge c = \bigvee \{b \wedge s : s \in S\}$ および $b \wedge s$ は $s$ または $0$ になります。ということで$b = \bigvee \{s \in S : s \le b\}$。 $s \in S$ が $T$ にない場合は、すべての $t \in T$ に対して $s \wedge t = 0$、つまり $s \wedge \bigvee T = 0$ と $s \not\le \bigvee T$ になります。したがって、2 つのマップは互いに逆になり、$B_c \cong \mathcal{P}(S)$ になります。

*$\neg c$の下の部分。* $\neg c \ne 0$としましょう。 $\mathbb{Q}$ を、$e(d) \le \neg c$ を備えた $d \in D$ のセットとし、次数は $\mathbb{P}$ で、新しい最大要素 $\mathbb{1}$ を持ちます。それは数えられるほどです。 $f(d) = e(d)$ と $f(\mathbb{1}) = \neg c$ にしましょう。このマップ $f: \mathbb{Q} \to B_{\neg c}^+$ には、@thm:fpos-completion の 3 つのプロパティがあります。

- それは秩序を保ちます。
- $d$ と $d'$ に $\mathbb{P}$ の共通拡張子 $r$ を持たせ、$d'' \in D$ を $d'' \le r$ とします。次に、$e(d'') \le e(d) \le \neg c$、つまり $d'' \in \mathbb{Q}$ です。したがって、$\mathbb{Q}$ で互換性のない条件は $\mathbb{P}$ でも互換性がなく、その値は 0 を満たします。
- ゼロ以外の各 $b \le \neg c$ の下には、$d \in D$ を持ついくつかの $e(d)$ があり、この $d$ は $\mathbb{Q}$ 内にあります。

つまり、$B_{\neg c} \cong \operatorname{RO}(\mathbb{Q})$。 $\mathbb{Q}$ が原子がないことを示します。 $q \in \mathbb{Q}$にしましょう。 $\neg c$ より下には原子がないため、$0 < x < f(q)$ を持つ $x$ が存在します。 $d_1, d_2 \in \mathbb{Q}$ を $e(d_1) \le x$ および $e(d_2) \le f(q) \wedge \neg x$ と組み合わせます。それらは互換性がありません。 $\mathbb{P}$ は分離されており、$e(d_i) \le e(q)$ は $d_i \le q$ となるため、これらは $q$ より下になります。 @exr:fpos-same-completion、$\operatorname{RO}(\mathbb{Q}) \cong \operatorname{RO}(\operatorname{Fn}(\omega, 2))$の解決策により。

*例* ポセット $\{\mathbb{1}, a, b\}$ と $a \perp b$ は、2 つの原子を含む $\mathcal{P}(S)$ を与えます。ポセット $\operatorname{Fn}(\omega, 2)$ は 2 番目のケースを示します。 3 番目のケースでは、最大の要素 $\mathbb{1}$、1 つの条件 $a$、および各条件が $a$ と互換性がない $\operatorname{Fn}(\omega, 2)$ のコピーを取得します。こちらは$S = \{e(a)\}$。
:::

::: solution exr:fpos-two-colors
$\mathbb{P}$ を、$a$ と $p(a)$ が各 $a \in \operatorname{dom}(p)$ で同じ色になるように、$A$ の一部から $B$ までのすべての有限厳密増加関数 $p$ のセットとする。注文は$\supseteq$です。

セット $D_a = \{p : a \in \operatorname{dom}(p)\}$ は密です。 $p = \{(a_1, b_1), \dots, (a_n, b_n)\}$ を $a_1 < \dots < a_n$ とし、$a \notin \operatorname{dom}(p)$ とします。 $a_i < a < a_{i + 1}$ の場合、$b_i$ と $b_{i + 1}$ の間には、$a$ の色の要素 $b$ があります。 $a < a_1$ の場合は、$b' < b_1$ を選択します。$B$ にはエンドポイントがないため、これが存在します。 $b'$ と $b_1$ の間には、$a$ の色の要素 $b$ があります。 $a > a_n$のケースも同様です。 $n = 0$ の場合は、$a$ の色の $b \in B$ を選択します。いずれの場合も$p \cup \{(a, b)\} \in D_a$。 $A$と$B$を交換すると、$E_b = \{p : b \in \operatorname{ran}(p)\}$のセットが密になります。

これらは数え切れないほど多くの密なセットです。したがって、フィルター $G$ はそれらすべてを満たし、@thm:fpos-back-and-forth の証明と同様に、関数 $\bigcup G$ は $A$ から $B$ への同型写像です。各ペアは $p \in G$ にあるため、色は維持されます。
:::

::: solution exr:fpos-stone
1. $a \ne 0$ にしましょう。セット $\{b : a \le b\}$ は、$a$ を含む適切なフィルターです。適切なフィルターの空ではないチェーンの結合は、$0$ がどのフィルターにも含まれていないため、適切なフィルターになります。 Zorn の補題により、$a$ を含む最大の適切なフィルターが存在し、これは限外フィルターです。同様に、それぞれの適切なフィルターは限外フィルター内にあります。したがって、@thm:bool-stone が適用されます。$s$ は 1 対 1、$s(a \wedge b) = s(a) \cap s(b)$、$s(a \vee b) = s(a) \cup s(b)$、および $s(\neg a) = X \setminus s(a)$ です。
2. $s(1) = X$と$s(a) \cap s(b) = s(a \wedge b)$があります。したがって、セット $s(a)$ がトポロジの基礎を形成します。セット$s(a)$はオープンです。その補数である $s(\neg a)$ もオープンであるため、$s(a)$ はクローズされています。
3. セットの $s(a)$ は開閉しますので、$\operatorname{int} \overline{s(a)} = s(a)$ となり、通常のオープンになります。 $a \ne 0$ の場合、パート 1 では空ではありません。$a \le b$ の場合は、$s(a) \subseteq s(b)$。 $a$ と $b$ が $B^+$ で互換性がない場合は、$a \wedge b = 0$ と $s(a) \cap s(b) = \emptyset$ になります。空ではない通常の開セットには空ではない基底セットが含まれるため、$a \ne 0$ を含むいくつかの $s(a)$ が含まれます。
4. ポセット $\mathbb{P} = B^+$ とそのマップ $e$ を $\operatorname{RO}(\mathbb{P})$ に取り込みます。恒等マップ $f: B^+ \to B^+$ は @thm:fpos-completion の 3 つのプロパティを持ち、$B$ が完成します。したがって、$h: \operatorname{RO}(\mathbb{P}) \to B$ と $h(e(a)) = a$ の同型写像が存在します。パート 3 では、マップ $s: B^+ \to \operatorname{RO}(X)^+$ にもプロパティがあります。したがって、$h': \operatorname{RO}(\mathbb{P}) \to \operatorname{RO}(X)$ と $h'(e(a)) = s(a)$ の同型写像が存在します。ここで、$h' \circ h^{-1}$ は $B$ から $\operatorname{RO}(X)$ への同型写像であり、それぞれの $a$ を $s(a)$ に送信します。定理で $C = B$ を取り込んだときに、$B$ が完全であることを使用しました。 $B$ が完全でない場合、$\operatorname{RO}(X)$ は常に完全であるため、そのような同型は存在しません。
5. $W = \bigcup \{s(a) : a \in S\}$ にしましょう。パート 4 では、$s$ は $B$ から $\operatorname{RO}(X)$ への同型であるため、結合が維持され、$s(\bigvee S) = \neg \neg W = \operatorname{int} \overline{W}$ になります。つまり$s(\bigvee S) \subseteq \overline{W}$。セット $s(\bigvee S)$ には $W$ が含まれており、閉じられているため、$\overline{W}$ も含まれています。
:::

::: solution exr:fpos-maximal-antichains
セクション 4.9 のプログラムはすべてのアンチチェーンをリストし、そのうちのどれが最大であるかを示します。 $\mathbb{P} = \operatorname{Fn}(3, 2)$ を取り出し、サイズを数えてください。

```go file=examples/F9/posets/posets.go region=sizes
_, sizes := P.CountAntichains()
count := map[int]int{}
for _, n := range sizes {
    count[n]++
}
```

アンチチェーンは最大 154 個あります。

|サイズ | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
|---|---|---|---|---|---|---|---|---|
|番号 | 1 | 3 | 12 | 33 | 50 | 42 | 12 | 1 |

最大のものには 8 つの要素があります。これは、3 から 2 までの関数で構成され、3 つの場所のそれぞれに値があります。これより大きなアンチチェーンはありません。各条件はこれら 8 つの関数の少なくとも 1 つの一部であり、互換性のない 2 つの条件が同じ関数の一部になることはありません。
:::

::: solution exr:fpos-lean
```lean
import Mathlib.Order.Ideal

open Order OrderDual

example {P : Type*} [Preorder P] (p : P) (D : ℕ → Set P)
    (dense : ∀ n q, ∃ d ∈ D n, d ≤ q) :
    ∃ G : Set P, p ∈ G ∧ (∀ q ∈ G, ∀ r, q ≤ r → r ∈ G) ∧
      (∀ q ∈ G, ∀ r ∈ G, ∃ s ∈ G, s ≤ q ∧ s ≤ r) ∧ ∀ n, ∃ d ∈ D n, d ∈ G := by
  let C (n : ℕ) : Cofinal Pᵒᵈ :=
    ⟨ofDual ⁻¹' D n, fun q => dense n (ofDual q)⟩
  let I := idealOfCofinals (toDual p) C
  refine ⟨toDual ⁻¹' I, mem_idealOfCofinals _ C, ?_, ?_, ?_⟩
  · exact fun q hq r hqr => I.lower (toDual_le_toDual.2 hqr) hq
  · exact fun q hq r hr => I.directed (toDual q) hq (toDual r) hr
  · exact fun n => cofinal_meets_idealOfCofinals _ C n
```

The type `Pᵒᵈ` is `P` with the opposite order. A dense set of `P` is a cofinal set there, and an ideal there is a filter on `P`. The set `C n` is the dense set `D n`, seen in `Pᵒᵈ`, and `I` is the ideal that Mathlib builds from `p` and these sets.目標の 4 つの部分は、この理想に関する事実です。つまり、`p` が含まれており、一方向に閉じており、任意の 2 つのメンバーに境界があり、各 `C n` を満たしています。ポセットの最大の要素は必要ありません。`G` は上向きに閉じられ、`p` を含むため、`p` より上の各条件が含まれます。
:::
