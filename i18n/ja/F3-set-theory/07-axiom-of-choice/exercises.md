---
title: 演習
---

::: exercise exr:cho-finite-families {level=1}
$\mathcal{F} = \{\{1, 2\}, \{3\}, \{2, 5, 7\}\}$ にしましょう。

1. $\mathcal{F}$ の選択関数をペアのセットとして書き留めます。
2. $\mathcal{F}$ には選択関数がいくつありますか?
3. $n$ の素セットのファミリーのサイズは $k_1, \dots, k_n \ge 1$ です。選択関数はいくつあり、横断関数はいくつありますか?
:::

::: exercise exr:cho-maximal-small {level=1}
部分的に順序付けされた各セットの最大要素を見つけて、そのセットに最大の要素があるかどうかを判断します。

1. $\{1, 2, \dots, 10\}$ は割り切れる順に並べられます。
2. $\{1, 2, 3\}$ の適切なサブセット (包含順)。
3. $\mathbb{Z}$ と通常の順序です。
:::

::: exercise exr:cho-chains-bounds {level=1}
1. 包含順の $\mathcal{P}(\omega)$ で、$n \in \omega$ に対するセット $\{0, 1, \dots, n\}$ のチェーンの上限を見つけます。どれが一番少ないでしょうか？
2. 通常の順序の間隔 $(0, 1)$ では、チェーン $(0, \tfrac{1}{2})$ に上限はありますか?チェーンは$(0, 1)$ですか？
3. $(0, 1)$ に極大要素がない理由と、ゾーンの補題のどの仮説が失敗するかを説明してください。
:::

::: exercise exr:cho-forms-proof {level=2}
ZF で、@prop:cho-forms のパート 2 がパート 1 を暗示し、パート 3 がパート 2 を暗黙することを ZF で直接証明します。 2 番目の場合、$(i, a)$ と $a \in A_i$ のペアのセットから $I$ への射影を使用します。
:::

::: exercise exr:cho-independent-graph {level=2}
1. Tukey の補題ではなく Zorn の補題を使用して、各グラフが最大独立集合を持つことを証明します。
2. $G$ を、各 $n$ の $n$ と $n + 1$ の間にエッジがある $\omega$ 上のグラフとする。偶数が最大独立集合を形成することを示します。 $1$ と $4$ を含む最大の独立集合を見つけます。
:::

::: exercise exr:cho-finite-extension {level=2}
サイズに関する帰納法によって、選択を使用せずに、有限集合上の各部分順序が線形拡張を持つことを証明します。次に、線形拡張が 1 つだけある有限部分順序が全順序であることを証明します。
:::

::: exercise exr:cho-count-extensions {level=2 compute=true}
`examples/F3/zorn` パッケージを使用するか、手で数えてください。

1. $n = 1, \dots, 5$ の場合、$n$ ポイントに比較可能なペアがない次数の線形拡張をカウントします。式を与えてください。
2. $a \le c$ と $b \le d$ の場合は、$(a, b) \le (c, d)$ の順序で $\{0, 1\} \times \{0, 1\}$ の線形拡張をカウントします。
3. 包含順に並べられた $\{1, 2, 3\}$ のサブセットの線形拡張をカウントします。
4. $12$ の約数の線形拡張をカウントし、@fig:cho-szpilrajn と比較します。
:::

::: exercise exr:cho-szpilrajn-step {level=3}
$M$ を $A$ の半順序とし、$a, b \in A$ を $M$ で比較不可とします。 $M' = M \cup \{(x, y) : x \mathrel{M} a \text{ and } b \mathrel{M} y\}$ が半順序であることを証明します。これで@thm:cho-szpilrajnの証明は完了です。
:::

::: exercise exr:cho-zorn-from-hausdorff {level=3}
ZF で、ハウスドルフの極大原理 (@prop:cho-hausdorff) がツォルンの補題を意味していることを証明します。
:::

::: exercise exr:cho-comparability-choice {level=3}
ZF で、「各セットが何らかの順順序数に注入される」というステートメントが選択公理を暗示していることを証明します。次に、@prop:cho-comparability がこのステートメントとの比較可能性をどのように低下​​させるか、およびその証明が置換を使用する場所を説明します。
:::

::: exercise exr:cho-tukey-choice {level=3}
ZF で、Tukey の補題が選択公理を意味していることを証明します。空ではない集合の族 $\mathcal{F}$ の部分選択関数が、ペアの集合として、有限文字の族を形成することを示します。
:::

::: exercise exr:cho-dc-cc {level=3}
ZF で、依存的な選択が可算的な選択を意味することを証明します。 $(A_n)_{n \in \omega}$ を空でない集合とする。 $\mathsf{DC}$ を $(a_0, \dots, a_{n-1})$ と $a_i \in A_i$ の有限数列の集合に適用し、「$t$ は $s$ を 1 項拡張する」という関係を適用します。
:::

::: exercise exr:cho-total-order {level=3}
1. @thm:cho-szpilrajn から、各セットに合計次数があることを証明します。
2. 合計順序 $\le$ を持つ各セット $A$ と、空ではない各サブセットの最小要素を選択する関数が $\le$ によって適切に順序付けされていることを証明します。
3. パート 1 で整序定理が示されていない理由を説明してください。
:::

::: exercise exr:cho-zermelo-proofs {level=4 source=zermelo1908b}
van Heijenoort の翻訳で、Zermelo の 1904 年 [@zermelo1904] の証明と 1908 年 [@zermelo1908b] の 2 番目の証明を読んでください。各証明は選択関数をどのように使用しますか?また、各証明はリストがセット全体をカバーしていることをどのように示しますか?順順序数とハートグスの定理を使用する @thm:cho-well-ordering の証明と両方を比較してください。
:::

::: exercise exr:cho-zorn-paper {level=4 source=zorn1935}
1935 年の Zorn の論文 [@zorn1935] を読んでください。この章の言葉で彼の最大の原則を述べてください。彼はそれを使って代数のどの定理を証明しますか?また、連鎖に上限があることを各証明のどの段階で確認しますか?
:::

::: exercise exr:cho-kuratowski-paper {level=4 source=kuratowski1922}
Kuratowski の 1922 年 [@kuratowski1922] の論文の中で、集合族に対する彼の最大原理を述べている部分を読んでください。これを Zorn の補題および Tukey の補題と比較してください。どの仮説が家族に当てはまっているのか、そして論文はそれをどのように証明しているのでしょうか?
:::

::: exercise exr:cho-szpilrajn-paper {level=4 source=szpilrajn1930}
1930 年 [@szpilrajn1930] の Szpilrajn の論文を読んでください。彼は部分順序を拡張するためにどの選択原理を使用しますか?また、部分順序からより大きな順序へのステップは、$M'$ または @thm:cho-szpilrajn の順序とどのように比較されますか?
:::
