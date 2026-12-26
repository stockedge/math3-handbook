---
title: フォン・ノイマン序数
---

比較定理は、同型写像に至るまでのすべての整数を 1 行にまとめます。自然数 3 が 3 つの要素の各セットを表すように、その線上の各位置を表すセットが必要です。第 2 章では、自然数をセット ($0 = \varnothing$ および $n + 1 = n \cup \{n\}$) として構築しました。これにより、各自然数はより小さい自然数のセットになります。このセクションでは、そのアイデアを $\omega$ を超えて取り上げます。

## 推移集合

第 2 章で、$x$ の要素の各要素が $x$ の要素である場合、集合 $x$ は *推移的* であることを思い出してください。つまり、$z \in y$ と $y \in x$ の場合は、$z \in x$ になります。つまり、$y \in x$ は $y \subseteq x$ を意味します。自然数は推移集合であり、$\omega$ も同様です。セット $\{\{\varnothing\}\}$ は次ではありません。 $\varnothing$ はその要素 $\{\varnothing\}$ の要素ですが、その要素ではありません。

この章では、「推移的」という言葉には 2 番目の意味があります。つまり、$x \mathrel{R} y$ と $y \mathrel{R} z$ が $x \mathrel{R} z$ を与えるとき、関係 $R$ は推移的 (@def:transitive) になります。二つの意味が合致します。 $x$ が推移集合であり、その要素が推移集合である場合、$x$ 上の関係 $\in$ は推移的です。$u \in v$ および $v \in w$ と $w \in x$ の場合、$w$ は推移集合であるため、$u \in w$ になります。

## 順序数

::: definition def:wo-ordinal (序数)
**順序**は、厳密な意味では、リレーション $\in$ によって適切に順序付けされた推移集合 $\alpha$ です。リレーション $\{(x, y) \in \alpha \times \alpha : x \in y\}$ は、$\alpha$ の適切な順序です。順序数にはギリシャ小文字の $\alpha, \beta, \gamma, \dots$ を使用し、$\alpha \in \beta$ には $\alpha < \beta$ と書きます。
:::

::: lean def:wo-ordinal
:::

これは、後の本の形でのフォン・ノイマンの定義です。 1923 年のフォン ノイマンの論文は、各順序数はその前の順序数の集合であるという原則から始まりました。次の命題は、2 つの形式が一致することを示しています。

::: example ex:wo-ordinal-examples (序数)
1. 空集合 $0 = \varnothing$ は順序数です。これは推移的であり、空の関係によって順序付けされます。
2. それぞれの自然数は順序数です。たとえば、$3 = \{0, 1, 2\}$ は推移的で、その上の $\in$ は $0 \in 1 \in 2$ で、$0 \in 2$ になります。注文は$0 < 1 < 2$です。
3. 自然数の集合 $\omega$ は順序数です。これは推移的であり、第 2 章の作業により、$m \in n$ は、$m < n$ が $\mathbb{N}$ の順序になったときに正確に当てはまります。 したがって、$\in$ は、整序原理 (@thm:well-ordering) によって $\omega$ を整列させます。
4. 集合 $\omega + 1 = \omega \cup \{\omega\} = \{0, 1, 2, \dots, \omega\}$ は順序数です。その順序は、$\mathbb{N}$ のコピーにもう 1 つのポイント $\omega$ を加えたものです。つまり、$\mathbb{N} \cup \{\infty\}$ の順序です。
5. 集合 $\{1\} = \{\{0\}\}$ は推移的ではないため、順序数ではありません。セット $\{0, 2\}$ も推移的ではありません: $1 \in 2$ および $1 \notin \{0, 2\}$。
:::

@fig:wo-von-neumann は、リレーション $\in$ を円弧として、最初のものを描画します。

::: figure fig:wo-von-neumann {fig=f3-wo-von-neumann width=0.95}
順序数 $0$ から $4$ および $\omega$。点からその左側の点までの円弧は、「〜の要素である」ことを意味します。各順序数は、その前のすべての順序数に結合され、他には何も結合されません。それは、より小さい順序数のセットです。
:::

定義には、「$\alpha$ には $x \in x$ を持つ要素 $x$ がありません」という句がありません。必要ありません。 $\alpha$ の関係 $\in$ は厳密な順序であるため、$\alpha$ では反射的ではありません。$x \in \alpha$ に $x \in x$ はありません。また、$\alpha \notin \alpha$。$\alpha \in \alpha$ の場合、$\alpha$ は、$\alpha$ と $x \in x$ の要素 $x$ です。したがって、定義では、基盤のこの部分は無料で提供されます。

## 順序数の要素

::: proposition prop:wo-ordinal-elements (序数の要素)
$\alpha$ を順序数とします。

1. $\alpha$ の各要素 $\beta$ は順序数であり、$\beta = \alpha_\beta$、$\alpha$ の $\beta$ の下のセグメントです。
2. $\beta$ が順序数で、$\beta \cong \alpha$ の場合は、$\beta = \alpha$ になります。
:::

::: proof
1. $\beta \in \alpha$ にしましょう。 $\alpha$ は推移的であるため、$\beta \subseteq \alpha$ になります。 $\beta$ の下のセグメントは $\alpha_\beta = \{x \in \alpha : x \in \beta\} = \beta \cap \alpha = \beta$ です。したがって、$\beta$ は、$\alpha$ のサブセットとして、$\in$ によって適切に順序付けされています。 $\beta$ が推移的であることはまだわかりません。 $z \in y$ と $y \in \beta$ にしましょう。次に、$y \in \alpha$、および $z \in \alpha$ ($\alpha$ は推移的であるため)。ここで、$z \in y$ と $y \in \beta$ は $\alpha$ の要素間の関係であり、$\in$ は $\alpha$ 上の推移的な関係になります。つまり$z \in \beta$。
2. $f : \alpha \to \beta$ を同型とする。セット $S = \{x \in \alpha : f(x) \ne x\}$ は、$\alpha$ のサブセットです。空でない場合は、$x$ をその最小要素とします。次に、$y \in x$ ごとに $f(y) = y$ になります。 $f$ は同型なので、$f(x)$ 以下の $\beta$ の要素は、$x$ 以下の $\alpha$ の要素のイメージになります。パート 1 により、$\alpha$ および $\beta$ に適用され、
$$ f(x) = \beta_{f(x)} = \{f(y) : y \in x\} = \{y : y \in x\} = x , $$
それは誤りです。したがって、$S$ は空、$f$ は ID、そして $\alpha = \beta$ です。
:::

::: lean prop:wo-ordinal-elements
:::

パート 1 はフォン ノイマンの定義形式です。順序数はその下にある順序数のセット $\alpha = \{\beta : \beta \in \alpha\}$ であり、これらのそれぞれがマークするセグメントです。パート 2 では、同型型の整次数には最大でも 1 つの順序数しか含まれないと述べています。 @sec:wo-order-types は、ちょうど 1 つあることを示します。

## 任意の 2 つの順序数は比較可能です

::: proposition prop:wo-ordinal-trichotomy (序数は線形に順序付けされます)
順序数 $\alpha$ および $\beta$ の場合、$\alpha \in \beta$、$\alpha = \beta$、および $\beta \in \alpha$ のいずれかが当てはまります。さらに、$\alpha \in \beta$ は、$\alpha \subsetneq \beta$ のときに正確に成立します。
:::

::: proof
一部の $\gamma \in \beta$ については @thm:wo-comparison、$\alpha \cong \beta$、または $\alpha \cong \beta_\gamma$、一部の $\delta \in \alpha$ については $\alpha_\delta \cong \beta$。 @prop:wo-ordinal-elements により、$\beta_\gamma = \gamma$ は順序数であるため、2 番目のケースでは、同じ命題のパート 2 により $\alpha = \gamma \in \beta$ になります。同様に、最初のケースでは $\alpha = \beta$ が与えられ、3 番目のケースでは $\beta \in \alpha$ が与えられます。多くても次のことが当てはまります: $\alpha \in \alpha$ は偽で、$\alpha \in \beta \in \alpha$ は $\alpha$ の推移性により $\alpha \in \alpha$ を与えます。

$\alpha \in \beta$ の場合、$\beta$ としての $\alpha \subseteq \beta$ は推移的であり、$\alpha \ne \beta$ です。逆に、$\alpha \subsetneq \beta$ の場合、$\alpha = \beta$ は false となり、$\beta \in \alpha$ は $\alpha \subseteq \beta$ として $\beta \in \beta$ を返します。つまり$\alpha \in \beta$。
:::

::: lean prop:wo-ordinal-trichotomy
:::

したがって、順序数の $<$ の順序は $\in$ で、$\le$ は $\subseteq$ になります。 $\alpha \le \beta$ は 3 つの方法で読み取ることができます。$\alpha$ は $\beta$ の前または後にあり、$\alpha$ は $\beta$ の一部であり、順序の整った $\alpha$ は $\beta$ の最初のセグメントまたは $\beta$ と同型です。

## 順序数のセット

::: proposition prop:wo-sup (序数のセット)
1. 順序数の空ではない各セット $S$ には、最小要素、つまり $\bigcap S$ があります。
2. 順序数の推移的なセットが順序数です。
3. 順順序数の各セット $S$ について、$\bigcup S$ は順順序数であり、$S$ の最小上限、つまり、各 $\alpha \in S$ の $\alpha \le \gamma$ を持つ最小順順序数 $\gamma$ です。
:::

::: proof
1. $\alpha \in S$ を取得してください。 $\alpha \cap S$ が空の場合、$S$ の要素は $\alpha$ より下になく、$\alpha$ は @prop:wo-ordinal-trichotomy による $S$ の最小要素です。そうでない場合、$\alpha \cap S$ は $\alpha$ の空ではないサブセットであり、$\alpha$ の順序で最小要素 $\beta$ を持ちます。この場合、$\beta$ は $S$ の最小要素です。$\gamma \in \beta$ を持つ要素 $\gamma \in S$ は $\alpha$ にあり、$\alpha$ は推移的であるため、$\beta$ の下の $\alpha \cap S$ にあります。最小要素 $\mu$ は、$S$、つまり $\mu \subseteq \bigcap S$、および $\bigcap S \subseteq \mu$ の各要素のサブセットです。
2. $T$ を順序数の推移的なセットとする。 @prop:wo-ordinal-trichotomy により、関係 $\in$ は $T$ 上の厳密な線形順序です。$T$ の要素は推移的な集合であり、任意の 2 つの要素は比較できるため、これは非帰納的で推移的です。パート 1 では、$T$ の空でない各サブセットには最小要素があります。したがって、$T$ は順序数です。
3. 集合 $\bigcup S$ は、@prop:wo-ordinal-elements による順序数の集合です。これは推移的です。$y \in x \in \bigcup S$ の場合、一部の $\alpha \in S$ については $x \in \alpha$、$\alpha$ としての $y \in \alpha$ は推移的です。パート 2 では順序数になります。それぞれの $\alpha \in S$ には $\alpha \subseteq \bigcup S$ があるため、$\alpha \le \bigcup S$ になります。各 $\alpha \in S$ に対して $\alpha \le \gamma$ の場合、各 $\alpha$ に対して $\alpha \subseteq \gamma$、つまり $\bigcup S \subseteq \gamma$、つまり $\bigcup S \le \gamma$ になります。
:::

::: lean prop:wo-sup
:::

$S$ の上限である $\bigcup S$ を $\sup S$ と書きます。 $S$ に最大の要素がある場合、$\sup S$ がその要素です。たとえば、$\sup \{2, 5, 3\} = 2 \cup 5 \cup 3 = 5$。そうでない場合、$\sup S$ はセットに含まれない新しい順序数 $\sup \{0, 2, 4, 6, \dots\} = \omega$ になります。

和集合公理 (@def:zfc-union) により、$\bigcup S$ が集合となります。パート 3 には $S$ がセットである必要があります。次のセクションでは、順序数を削除できないことを示します。順序数は集合を形成せず、「すべての順序数の最高値」は存在しません。

::: check chk:wo-ordinals
1. 次のセットのうち順順序数はどれですか: $\{0, 1, 3\}$、$\{0, 1, 2, 3\}$、$\{0, \{0\}, \{\{0\}\}\}$、$\omega \setminus \{0\}$?
2. $\sup \{1, 4\}$、$\sup \omega$、$\sup (\omega + 1)$とは何ですか?
3. $\alpha \cap \beta$ が任意の順序数 $\alpha$ と $\beta$ の順序数であることを示し、どれであるかを言います。
:::
