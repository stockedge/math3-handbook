---
title: 汎用オブジェクトの機能
---

このセクションでは、汎用フィルターが提供できる 3 つの新しいオブジェクトを示します。次に、4 つの形式の定義を示します。

このセクションでは、$M$ は ZFC の可算推移モデルです。ここでの「実際の」とは、$\omega$ から $2$ までの関数、またはそのような関数 $g$ に属する集合 $\{n : g(n) = 1\}$ です。

## 汎用フィルターの機能

$\mathbb{P} = \operatorname{Fn}(\omega, 2)$ と、条件 $\{(0, 1)\}$、$\{(0, 1), (1, 0)\}$、$\{(0, 1), (1, 0), (2, 0)\}$ などを含むフィルター $G$ を考えてみましょう。それらの結合は、関数 $g$ と $g(0) = 1$、$g(1) = 0$、$g(2) = 0, \dots$ です。したがって、フィルターの代わりに関数 $\bigcup G$ について話すことができます。

::: proposition prop:fpos-generic-function (汎用フィルターの機能)
$I, J \in M$ を $J \ne \emptyset$ とし、$\kappa$ を $M$ の無限基数とします。 $\mathbb{P} = \operatorname{Fn}(I, J, \kappa)^M$ とし、$G$ を $M$ ではなく $\mathbb{P}$ で汎用とし、$g = \bigcup G$ とします。

1. $g$ は、$I$ から $J$、および $G = \{p \in \mathbb{P} : p \subseteq g\}$ までの関数です。
2. $M$ の $|I| \ge \kappa$ の場合、$g$ はそれぞれの値 $j \in J$ をとります。
3. $M$ および $J$ の $|I| \ge \kappa$ に少なくとも 2 つの要素がある場合は、$g \notin M$。
:::

::: proof
*パート 1.* $G$ の任意の 2 つのメンバーは互換性があるため、各共通箇所で一致し、$g$ は関数です。各 $i \in I$ のセット $D_i = \{p \in \mathbb{P} : i \in \operatorname{dom}(p)\}$ は $M$ にあります。 $i$ に値を追加できるので、密度が高くなります。つまり、$G \cap D_i \ne \emptyset$、および$i \in \operatorname{dom}(g)$です。

$p \in G$の場合は$p \subseteq g$。次に、$p \in \mathbb{P}$ を $p \subseteq g$ にします。セット $\{q \in \mathbb{P} : q \le p \text{ or } q \perp p\}$ は $M$ 内にあり、密です。$p$ と互換性のない条件は、$p$ の下に拡張子があります。このセットでは $q \in G$ を選択してください。関数 $q$ と $p$ は両方とも $g$ の一部であるため、互換性があります。したがって、$q \le p$、および $p \in G$ となります。

*パート 2.* $j \in J$ にしましょう。セット $\{p \in \mathbb{P} : p(i) = j \text{ for some } i \in \operatorname{dom}(p)\}$ は $M$ 内にあります。各条件で一部の $i \in I$ が空いているため、密度が高くなります。したがって、$G$ はそれを満たします。

*パート 3.* ポセットはアトムレスなので、@prop:fpos-not-in-model による $G \notin M$。パート 1 により、$M$ は $g$ から $G$ を定義できました。つまり$g \notin M$。
:::

## 3 つのオブジェクト

*新しい実数。* $I = \omega$ および $J = 2$ の場合、$M$ にはない関数 $g: \omega \to 2$ を取得します。 $M$の各要求を満たします。したがって、$\{n : g(n) = 1\}$ はセクション 4.1 のセット $b$ です。

*$\omega$ から大きな順順序数へのマップ。* $\lambda \in M$ を無限順順序数とし、$\operatorname{Fn}(\omega, \lambda)$ をとります。条件は、$\{(0, \omega + 1), (3, 7)\}$ などの値の有限リストです。パート 2 では、$g$ は $\omega$ から $\lambda$ へのマップであると述べています。 $\lambda$ を $M$ で不可算にします (たとえば、$\lambda = \omega_1^M$)。 $M$ には、$\omega$ から $\lambda$ へのマップはありません。しかし、$M$ と $G$ の要素を含む ZF の各推移モデルにはそのようなマップがあり、そこには $\lambda$ が数えられます。したがって、$M$ が $\omega_1$ と呼ぶ順序数は、より大きなモデルでは基数ではありません。 $\operatorname{Fn}(\omega, \lambda)$ が $\lambda$ に *崩壊する* と言います。

*さまざまな実数の長いリスト。* $M$ が $\omega_2$ を呼び出す順序数である $\lambda = \omega_2^M$ を $\operatorname{Fn}(\lambda \times \omega, 2)$ とします。条件は、$\alpha < \lambda$ ごとに行、$n \in \omega$ ごとに 1 つの列を持つ、0 と 1 のテーブル内の有限多数のエントリを決定します。汎用関数 $g: \lambda \times \omega \to 2$ がテーブルに入力されます。行番号 $\alpha$ は、$g_\alpha(n) = g(\alpha, n)$ を含む実際の $g_\alpha$ です。

2行が違います。 $\alpha \ne \beta$の場合は検討してください
$$ D_{\alpha, \beta} = \{p : p(\alpha, n) \ne p(\beta, n) \text{ for some } n \text{ with } (\alpha, n), (\beta, n) \in \operatorname{dom}(p)\} . $$
このセットは$M$です。それは密です。条件 $p$ は有限であるため、$p$ が何も決定しない列 $n$ があります。値 $p(\alpha, n) = 0$ と $p(\beta, n) = 1$ を追加します。したがって、$G$ は $D_{\alpha, \beta}$、および $g_\alpha \ne g_\beta$ と一致します。 $\omega_2^M$ から実数へのマップ $\alpha \mapsto g_\alpha$ は 1 対 1 です。

::: pitfall
これは、[[連続仮説]] がより大きなモデルで失敗することをまだ示していません。集合 $\omega_2^M$ は、$\mathbf{V}$ の可算順序数です。より大きなモデルでは、少なくとも $\omega_2^M$ 多くの実数がありますが、$\omega_2^M$ は依然として 2 番目の数えられない基数ですか?上記の $\operatorname{Fn}(\omega, \lambda)$ の例は、汎用フィルターが基数を破壊できることを示しています。第 6 章では、$\operatorname{Fn}(\lambda \times \omega, 2)$ の質問に答えます。
:::

## 定義の 4 つの形式

::: proposition prop:fpos-equivalent (汎用フィルターはどのセットを満たす必要がありますか?)
$\mathbb{P} \in M$ を強制法ポーズセットとし、$G$ を $\mathbb{P}$ のフィルターとします。以下は同等です。

1. $G$ は各密集合 $D \in M$ を満たすため、$G$ は $M$ よりも汎用的です。
2. $G$ は、各開いた密集合 $D \in M$ を満たします。
3. $G$ は各プリデンス セット $D \in M$ を満たします。
4. $G$ は、各最大アンチチェーン $A \in M$ を満たします。
:::

::: proof
*1 から 2 まで。* 開いた密集セットは密集しています。

*2 から 3.* $D \in M$ を優先させます。その下向きのクロージャ $\mathord{\downarrow} D$ は $M$ 内にあり、オープンデンスです (セクション 4.2)。 $q \in G \cap \mathord{\downarrow} D$ を取得してください。次に、一部の $d \in D$ については $q \le d$、$G$ が上向きに閉じられているため、$d \in G$ になります。

*3 から 4 まで。* 最大のアンチチェーンは @lem:fpos-maximal-antichain のパート 2 に優先されます。

*4から1へ。* $D \in M$を密にします。選択公理は $M$ で真であるため、@lem:fpos-maximal-antichain は $M$ で真です。そのパート 3 では、$M$ の最大のアンチチェーンである $A \in M$ と $A \subseteq D$ のセットが提供されます。この概念は絶対的なので、$A$ は最大のアンチチェーンです。 $p \in G \cap A$ を取得してください。続いて$p \in G \cap D$。
:::

4 番目の形式は、「決定」という言葉を説明します。最大アンチチェーン $A \in M$ は、$a \in A$ ごとに 1 つの答えを持つ質問です。汎用フィルターには、$A$ の * 正確に 1 つの* 要素が含まれます。命題により少なくとも 1 つ、$A$ の 2 つのメンバーが互換性がないため、最大でも 1 つです。たとえば、条件 $\{(5, 0)\}$ と $\{(5, 1)\}$ は、「$g(5)$ とは何ですか?」という質問に対する 2 つの答えです。

## 条件以下で密

多くの場合、セットは、$G$ であることがわかっている条件の下でのみ密度が高くなります。これで十分です。

::: proposition prop:fpos-dense-below (メンバーの下に密集)
$G$ を $M$ ではなく $\mathbb{P}$ で汎用とし、$E \in M$ を $E \subseteq \mathbb{P}$ とします。

1. $E$ が $p \in G$ よりも低い場合は、$G \cap E \ne \emptyset$ になります。
2. $G \cap E \ne \emptyset$、または各 $e \in E$ と互換性のない $q \in G$ があります。
3. $G'$ が $G \subseteq G'$ を備えた $\mathbb{P}$ のフィルターの場合、$G' = G$。
:::

::: proof
*パート 1.* $D = E \cup \{q \in \mathbb{P} : q \perp p\}$ にしましょう。このセットは$M$です。それは密です: $q \in \mathbb{P}$ にしましょう。 $q \perp p$の場合は$q \in D$。そうでない場合は、$r \le p$ を $r \le q$ と組み合わせてから、$e \in E$ を $e \le r$ と組み合わせてください。したがって、$G$ は $D$ と一致します。 $G$ のメンバーは $p$ と互換性がないため、$G$ は $E$ と一致します。

*パート 2.* $D$ を、一部の $e \in E$ については $q \le e$、すべての $e \in E$ については $q \perp e$ となるような条件 $q$ のセットとします。それは $M$ であり、密です。第 2 種ではない条件は、一部の $e \in E$ と互換性があるため、第 1 種の拡張を持ちます。 $q \in G \cap D$ を取得してください。 $q \le e$ と $e \in E$ の場合は、$e \in G \cap E$。そうでない場合は、$q$ が希望通りです。

*パート 3.* $p \in G'$ にしましょう。 $p \notin G$ の場合、$E = \{p\}$ のパート 2 では、$q \perp p$ を含む $q \in G$ が得られます。ただし、$q$ と $p$ は両方ともフィルター $G'$ 内にあります。これは矛盾です。
:::

::: example ex:fpos-generic-ultrafilter (一般的なフィルターで取得された側面)
$\mathbb{P}$ を、包含順に並べた $M$ 内にある $\omega$ の無限のサブセットのポセットとし、$G$ を $M$ の総称とします。 $G$に偶数の集合$a$があるとします。 $E$ を、4 の倍数のみを含む、または 4 の倍数を含まない、$x \subseteq a$ を含むすべての $x \in \mathbb{P}$ の集合とします。偶数の無限集合の 2 つの部分のうちの 1 つが無限であるため、$a$ よりも密です。したがって、$G$ には、4 の倍数のセットまたはその他の偶数のセットが含まれます。同様に、$X \in M$ と $X \subseteq \omega$ のそれぞれについて、フィルター $G$ には、セット $X$ および $\omega \setminus X$ の 1 つだけが含まれます。
:::

::: check chk:fpos-what-it-does
1. $g: \omega \to 2$ を $\operatorname{Fn}(\omega, 2)$ の汎用フィルターの関数とします。無限に多くの $n$ に対して $g(n) = g(n + 1) = g(n + 2)$ を示します。
2. $\lambda = \omega_1^M$ とし、$g: \omega \to \lambda$ を $\operatorname{Fn}(\omega, \lambda)$ の汎用フィルターによって指定するとします。各 $\alpha < \lambda$ に、$g(n) = \alpha$ および $g(n + 1) = \alpha + 1$ を含む $n$ があることを示します。
3. 行 $g_\alpha$ のあるテーブルでは、$\alpha \ne \beta$ とします。無限に多くの $n$ に対して $g_\alpha(n) = g_\beta(n)$ を示します。
4. $E \in M$ を $G \cap E = \emptyset$ などの $\mathbb{P}$ のサブセットとします。 $E$ はプリデンスできるでしょうか?
:::
