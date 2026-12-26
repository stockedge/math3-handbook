---
title: 上向きのレーベンハイム・スコレムの定理
---

下方定理により構造は小さくなります。このセクションではサイズが大きくなります。コンパクト性により、多くの個別の要素を備えたモデルが得られ、$\mathfrak{A}$ の各要素に名前が付いた一連の文によって、$\mathfrak{A}$ がその基本的な部分構造になります。 2 つの定理を合わせると、無限モデルを使用した一次理論ではモデルのサイズが固定されないことがわかります。

## 基本的な図

$\mathfrak{A}$ を $\mathcal{L}$ 構造とします。 $\mathcal{L}_A$ を $a \in A$ ごとに新しい定数シンボル $c_a$ を持つ $\mathcal{L}$ とし、$\mathfrak{A}_A$ を $\mathcal{L}_A$ 構造とし、$c_a$ を $a$ として解釈する $\mathfrak{A}$ とします。 $\mathfrak{A}$の*要素図*は理論$\operatorname{Th}(\mathfrak{A}_A)$です。ここには、数式で表現できる $\mathfrak{A}$ の要素に関するすべての事実がリストされています。 $\mathcal{L}$ と $a_1, \dots, a_n \in A$ の式 $\varphi(x_1, \dots, x_n)$ の場合、$x_i$ の自由出現の代わりに $c_{a_i}$ を使用して $\mathcal{L}_A$ の文の $\varphi(c_{a_1}, \dots, c_{a_n})$ を書きます。

::: lemma lem:lsk-diagram (初等図のモデル)
$\mathfrak{B}'$ を $\operatorname{Th}(\mathfrak{A}_A)$ のモデルとし、$\mathfrak{B}$ を $\mathfrak{B}'$ から定数 $c_a$ を除いた $\mathcal{L}$ 構造とします。次に、マップ $h(a) = c_a^{\mathfrak{B}'}$ は、$\mathfrak{A}$ の $\mathfrak{B}$ への基本的な埋め込みです。
:::

::: proof
$\varphi(x_1, \dots, x_n)$ を $\mathcal{L}$ と $a_1, \dots, a_n \in A$ の式とし、$\sigma$ を文 $\varphi(c_{a_1}, \dots, c_{a_n})$ とします。置換補題 (@thm:fol-substitution) により、変数ごとに 1 回適用されます。$\mathfrak{A} \models \varphi[a_1, \dots, a_n]$ は $\mathfrak{A}_A \models \sigma$ の場合に限り、$\mathfrak{B}' \models \sigma$ は $\mathfrak{B} \models \varphi[h(a_1), \dots, h(a_n)]$ の場合にのみ適用されます。 $\mathfrak{A}_A \models \sigma$なら$\sigma \in \operatorname{Th}(\mathfrak{A}_A)$、つまり$\mathfrak{B}' \models \sigma$。 $\mathfrak{A}_A \models \sigma$ が失敗すると、$\neg \sigma \in \operatorname{Th}(\mathfrak{A}_A)$、つまり $\mathfrak{B}' \models \neg \sigma$ になります。したがって、$\mathfrak{B}' \models \sigma$ の場合に限り、$\mathfrak{A}_A \models \sigma$ となり、2 つの等価性が主張されます。
:::

$\mathfrak{A}$ の $h$ を $\mathfrak{B}$ に埋め込む基本は、$\mathfrak{A}$ を $h[A]$ の基本部分構造と同型にします。 $h[A]$ の要素の名前を $A$ の要素に変更し、$B$ の他の要素には新しいオブジェクトを使用します。これにより、$\mathfrak{A}$ の基本拡張である $\mathfrak{B}$ の同形コピーが得られます。したがって、特定のサイズの構造に基本的な埋め込みを行うと、同じサイズの基本的な拡張が得られます。

## 定理

次の定理では、「$K$ は少なくとも $A$ と同じ大きさである」ということは、$A$ から $K$ (@def:card-at-most) への注入があることを意味します。

::: theorem thm:lsk-upward (上向きのレーベンハイム・スコレムの定理)
$\mathfrak{A}$ を無限の $\mathcal{L}$ 構造とし、$K$ を少なくとも $A$ と同じ大きさで、$\mathcal{L}$ の式のセットとみなします。次に、$K$ から $B$ への全単射と、$\mathfrak{A}$ の $\mathfrak{B}$ への基本埋め込みを備えた $\mathcal{L}$ 構造の $\mathfrak{B}$ があります。
:::

::: proof
$\mathcal{L}_A$ に、各 $k \in K$ の新しい定数シンボル $d_k$ を追加し、
$$ \Sigma = \operatorname{Th}(\mathfrak{A}_A) \cup \{ \neg \, d_k = d_l : k, l \in K, \ k \neq l \} . $$
$\Sigma$ の有限サブセット $\Sigma_0$ は、有限個の定数 $d_k$ を言及します。 $A$ は無限であるため、これらを $\mathfrak{A}_A$ の $A$ の個別の要素として解釈し、他の $d_k$ を任意の要素として解釈できます。この構造は$\Sigma_0$のモデルです。 @thm:lsk-compactness とは、$\Sigma$ にはモデル $\mathfrak{C}'$ があります。定数 $d_k$ の値は個別であるため、$D = \{ d_k^{\mathfrak{C}'} : k \in K \}$ は、$K$ との全単射における $C$ のサブセットです。

$\Sigma$ の言語には、$\mathcal{L}$ のシンボルと、$A$ および $K$ の各要素に 1 つのシンボルがあります。セット $K$ は無限で、少なくとも $A$ および $\mathcal{L}$ の式のセットと同じ大きさです。したがって、F3 の基本算術によれば、その式のセットは $K$ よりも大きくなりません。 @rem:lsk-downward-general により、$\mathfrak{C}'$ は、$D \subseteq B$ と $K$ から $B$ への全単射を含む基本部分構造 $\mathfrak{B}'$ を持ちます。次に $\mathfrak{B}' \equiv \mathfrak{C}'$ ですので、$\mathfrak{B}'$ は $\Sigma$ のモデルになります。 @lem:lsk-diagram により、新しい定数を除いた $\mathfrak{B}'$ である $\mathcal{L}$ 構造の $\mathfrak{B}$ は、$\mathfrak{A}$ の基本的な埋め込みを持ちます。
:::

::: lean thm:lsk-upward
:::

@fig:lsk-sizes は、2 つの定理がサイズ間でどのように移動するかを示しています。それらを総合すると、次の結果が得られます。これを可算言語について述べます。式のセットに関する仮説は、無限の $K$ ごとに当てはまります。

::: corollary cor:lsk-no-fixed-size (無限大の各モデル)
$\mathcal{L}$ を可算とし、$T$ を無限モデルの $\mathcal{L}$ における理論とします。次に、各無限集合 $K$ に対して、$T$ には、宇宙が $K$ と全単射にあるモデルがあります。
:::

::: proof
$\mathfrak{A}$ を $T$ の無限モデルとする。 @thm:lsk-downward により、$\mathfrak{A}$ は可算基本部分構造 $\mathfrak{A}_0$ を持ち、これは $\mathfrak{A}$ が満たす文 $\lambda_n$ を満たすため、無限になります。 $K$ が可算であれば、$\mathfrak{A}_0$ がモデルになります。それ以外の場合、$K$ は少なくとも $A_0$ と可算数式のセットと同じ大きさであり、@thm:lsk-upward は要素として $\mathfrak{A}_0$ が埋め込まれた $\mathfrak{B}$ を与えます。次に $\mathfrak{B} \equiv \mathfrak{A}_0 \equiv \mathfrak{A}$ ですので、$\mathfrak{B}$ は $T$ のモデルになります。
:::

::: lean cor:lsk-no-fixed-size
:::

::: figure fig:lsk-sizes {fig=f2-lsk-sizes width=0.95}
可算言語で表した、無限モデルを含む理論のモデルのサイズ。コンパクト性により、大きな有限モデルから無限モデルが得られます。下方定理は、任意のモデルから可算的な基本部分構造に移行します。上向き定理は、可算モデルから、より大きなサイズごとの基本拡張に移行します。これらのモデルはすべて同じ文を満たします。
:::

したがって、無限モデルを使用する一次理論は、そのモデルを同型に修正することはできません。異なるサイズのモデルは同型ではありません。たとえば、$\operatorname{Th}(\mathfrak{N})$ には数えられないモデルがあり、$\operatorname{Th}(\mathfrak{R})$ には数えられるモデル (@ex:lsk-countable-reals) があります。理論によっては、モデルを特定のサイズに固定するものもあります。最小要素も最大要素も持たない密な線形次数の理論には、同型写像までの 1 つの可算モデル $(\mathbb{Q}, <)$ があります。第 9 章では、カントールの前後の議論によってこれを証明します。

::: check chk:lsk-upward
1. @thm:lsk-upward の証明において、なぜ有限部分集合 $\Sigma_0$ は $A$ が無限である必要があるのでしょうか?有限の $\mathfrak{A}$ では何が問題になるのでしょうか?
2. $\mathfrak{A}$ を有限構造とし、$\mathfrak{A} \preccurlyeq \mathfrak{B}$ とします。 $\mathfrak{A} = \mathfrak{B}$ を表示します。
3. $\operatorname{Th}(\mathbb{Z}, <)$ には数えられないモデルがありますか? $(\mathbb{Z}, <)$ と同型ではない可算モデルはありますか?
:::
