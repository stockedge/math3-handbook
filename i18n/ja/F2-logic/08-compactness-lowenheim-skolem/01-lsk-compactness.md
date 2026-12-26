---
title: コンパクトさ
---

第 4 章では、命題公式 (@thm:psc-compactness) のコンパクト性定理を証明しました。このセクションでは、一次文についてそれを証明します。証明も同じです。導出は有限であり、完全性定理によりモデルが導出に変わります。この章では、可算であると明記されていない限り、$\mathcal{L}$ は任意のサイズの言語です。

## 定理

$\mathcal{L}$ の文の集合 $T$ は、モデルがある場合に * 満足* します。 @def:psc-finitely-satisfiable のように、$T$ の各有限サブセットにモデルがある場合、それは *有限充足可能* です。 $T$ のモデルは $T$ の各サブセットのモデルであるため、満足可能な集合は有限に満足可能です。

::: theorem thm:lsk-compactness (コンパクトさ)
$T$を$\mathcal{L}$の文の集合とする。次に、$T$ の各有限サブセットにモデルがある場合に限り、$T$ にはモデルがあります。
:::

::: proof
上には 1 つの方向が示されています。もう 1 つは、$T$ の各有限サブセットにモデルがあるとし、$T$ にはモデルがないと仮定します。モデル存在定理 (@thm:henk-model-existence、$\mathcal{L}$ が不可算の場合は @prop:henk-any-language) により、$T$ は矛盾します。したがって、$\bot$ の導出があり、その未解決の仮定は $T$ にあります。導出は有限ツリーであるため、有限の多くの未解決の仮定があります。それらの集合を $T_0$ とします。この場合、$T_0$ は $T$ と $T_0 \vdash \bot$ の有限のサブセットになります。ただし、$T_0$ にはモデルがあるため、@cor:fnd-consistent-if-model で一貫しています。これは矛盾です。
:::

::: lean thm:lsk-compactness
:::

@thm:lsk-compactness を **1 次論理のコンパクト性定理**と呼びます。導出については何も述べていませんが、証明では導出が使用されます。 @sec:lsk-ultraproducts は、モデルを直接構築する証明を提供します。定理には結果に関する 2 番目の形式があります。

::: corollary cor:lsk-compactness-consequence (結果をもたらすコンパクトさ)
$T$ を文のセット、$\sigma$ を文とします。 $T \models \sigma$ の場合、$T$ の有限サブセット $T_0$ の場合は $T_0 \models \sigma$。
:::

::: proof
$T \models \sigma$ の場合、$T \cup \{\neg \sigma\}$ にはモデルがありません。 @thm:lsk-compactness によって、$T \cup \{\neg \sigma\}$ の一部の有限サブセットにはモデルがありません。このサブセットは有限 $T_0 \subseteq T$ の $T_0 \cup \{\neg \sigma\}$ に含まれているため、$T_0 \cup \{\neg \sigma\}$ にもモデルがありません。つまり、$T_0 \models \sigma$です。
:::

::: lean cor:lsk-compactness-consequence
:::

## コンパクトさをどのように活用するか

コンパクト性のほとんどの使用法は 1 つのパターンに従います。私たちは、無限の宇宙やすべての数値より大きい要素など、文の有限リストでは強制法できない特性を持つ構造を必要とします。私たちは、多くの場合、新しい定数記号を使用して、文のセット $T$ を書き留めます。そのモデルは、必要な構造です。次に、$T$ の各有限サブセットにモデルがあることを確認します。通常、そのようなサブセットは有限の多くの新しい定数を言及し、古い構造がそれらを解釈します。コンパクトさにより、$T$ のすべてのモデルが得られます。

::: example ex:lsk-infinite (任意に大規模なモデルを使用した理論)
$\mathcal{L} = \{E\}$ を二項関係記号 $E$ で表し、$T$ を $E$ が 2 つの要素の各クラスとの同値関係であるとします。
$$ \forall x \, E(x, x), \quad \forall x \, \forall y \, (E(x, y) \to E(y, x)), \quad \forall x \, \forall y \, \forall z \, ((E(x, y) \wedge E(y, z)) \to E(x, z)), $$
$$ \forall x \, \exists y \, (E(x, y) \wedge \neg (x = y) \wedge \forall z \, (E(x, z) \to (z = x \vee z = y))) . $$
$T$ の有限モデルには $2, 4, 6, \dots$ 要素があります。 「少なくとも $n$ 要素」という文 $\lambda_n$ または @prop:fol-at-least-n を追加します。 $T \cup \{\lambda_n : n \geq 1\}$ の有限サブセットには、有限多数の $n$ に対する $\lambda_n$ が含まれており、これらすべての $n$ よりも大きい $2m$ に対して、$2m$ 要素を含む $T$ のモデルがサブセットのモデルです。したがって、$T$ には無限モデルがあります。ここでは、$n = m$ のときの $\mathbb{N} \times \{0, 1\}$ と $(n, i) \mathrel{E} (m, j)$ の 1 つがわかりますが、引数にはそれは必要ありませんでした。
:::

この例は、最も単純な形のパターンです。 @sec:lsk-uses は一般的なステートメントを証明し、さらに 3 か所で同じパターンを使用しています。

::: check chk:lsk-compactness
1. $T = \{\lambda_1, \lambda_2, \lambda_3, \dots\} \cup \{\neg \lambda_{100}\}$ にしましょう。 $T$ は有限充足可能ですか?モデルはありますか？ @thm:lsk-compactness の証明のどのステップでモデルのない有限部分集合が見つかるでしょうか?
2. 数えられるほど多くの定数シンボルを含む $\mathcal{L} = \{c_0, c_1, c_2, \dots\}$ とし、$T = \{\neg (c_i = c_j) : i < j\}$ とします。 $T$ にモデルがあることを簡潔に示してから、モデルを与えます。
3. @cor:lsk-compactness-consequence の逆が成り立つことを示します。有限の $T_0 \subseteq T$ に対して $T_0 \models \sigma$ の場合、$T \models \sigma$ になります。
:::
