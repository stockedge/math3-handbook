---
title: あらゆる規模の言語
---

## リスト {#sec:henk-uncountable-link link=A2} の代わりの Zorn の補題

このセクションは、この章を A2 (@thm:fld-zorn) の [[zorns-lemma|Zorn の補題]] にリンクしており、本の残りの部分はそれに依存しません。これまで、$\mathcal{L}$ という言語は可算でした。これは、@thm:henk-lindenbaum で、$\mathcal{L}^{+}$ の文をリストに入れるために一度使用されました。実際には、あらゆる規模の言語が存在します。第 8 章では、構造体の各要素に新しい定数が追加され、その構造体は数えられない場合があります。

任意のサイズの言語 $\mathcal{L}$ の他の手順を参照してください。証人言語 $\mathcal{L}^{+}$ と証人公理のセット $W$ は、@def:henk-witness のように定義され、各ステージの各文 $\exists x \, \varphi$ に 1 つの新しい定数が付けられます。 @thm:henk-witness-conservative の証明には、一度に有限数の証人公理が必要であり、言語のサイズは使用されません。モデルという用語、@prop:henk-well-defined および @thm:henk-truth-lemma も文のリストを使用しません。したがって、第 4 章の最後のセクションのように、リンデンバウムの補題のみを変更する必要があり、ゾーンの補題がリストを置き換えます。

::: proposition prop:henk-any-language (あらゆる言語に対応する完全性)
$\mathcal{L}$ を任意のサイズの言語とする。 $\mathcal{L}$ の各一貫理論 $T$ は、$\mathcal{L}^{+}$ の最大一貫ヘンキン理論に含まれています。したがって、$T$ にはモデルがあり、$\mathcal{L}$ の各式 $\varphi$ に対して、$T \models \varphi$ は $T \vdash \varphi$ を意味します。
:::

::: proof
$P$ を、$\subseteq$ によって順序付けされた、$T \cup W$ を含む $\mathcal{L}^{+}$ 内の一貫した理論のセットとする。 @thm:henk-witness-conservativeによる$T \cup W \in P$なので、空ではありません。 $C$ を $P$ (@def:fld-chain) の空でない [[chain-in-order|chain]] とし、$U$ をそのメンバーの和集合とします。 $U$ からの $\bot$ の導出には、有限の多くの未解決の仮定があります。それぞれは $C$ のメンバー内にあり、$C$ はチェーンであるため、これらのメンバーの 1 つにそれらすべてが含まれます。そのメンバーは一貫性がありません。したがって、$U \in P$、および $U$ は $C$ の上限です。ゾーンの補題により、$P$ は最大要素 $T^{*}$ を持ちます。 $T^{*} \cup \{\sigma\}$ が文 $\sigma \notin T^{*}$ に対して一貫している場合、それは $P$ のより大きなメンバーになります。したがって、$T^{*}$ は最大一貫性があり、$W \subseteq T^{*}$ 以来のヘンキン理論です。残りは、@thm:henk-lindenbaum の代わりにこの $T^{*}$ を使用した、@thm:henk-model-existence と @thm:henk-completeness の証明です。
:::

この証明ではリストは作成されませんが、選択公理の形式である Zorn の補題が使用されます。可算言語の場合、@lem:henk-formulas-countable のリストはルールに従ってすべての選択を行い、選択形式は必要ありませんでした。

モデルのサイズは言語のサイズに従います。その世界は $\mathcal{L}^{+}$ の閉じた項の集合のイメージであり、これらは有限の記号列です。 $\mathcal{L}$ が無限の場合、$\mathcal{L}$ のシンボルの有限文字列のセットは $\mathcal{L}$ と同じサイズになり、$\mathcal{L}^{+}$ の各ステージでは最大でもその数の定数が追加されます。したがって、用語モデルには最大で $|\mathcal{L}| + \aleph_0$ 要素があり、$|\mathcal{L}| + \aleph_0$ は 2 つのサイズ $|\mathcal{L}|$ と $\aleph_0$ のうち大きい方です。文字列に関する事実は基数演算の定理ですが、本書では証明されていません。 F3 集合論がそれを証明しており、第 8 章では限界を使用しています。
