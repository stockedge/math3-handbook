---
title: カントールの定理
---

対角線の引数では、$\mathbb{N}$ について特別なことは何も使用されていません。セットを含む形式では、$\mathbb{N}$ のサブセットのリスト $S_0, S_1, \dots$ を取得し、$k \notin S_k$ を使用して $k$ のセット $D$ を構築しました。任意のセット $A$ からその累乗セットまでの関数でリストを置き換えると、同じセット $D$ が表示されます。その結果、各セットはその冪集合よりも小さくなります。

## 定理

::: theorem thm:cantor-power-set (カントールの定理)
$A$をセットとします。関数 $f \colon A \to \mathcal{P}(A)$ は全射的ではありません。
:::

::: proof
$f \colon A \to \mathcal{P}(A)$ を任意の関数とし、
$$ D = \{x \in A \mid x \notin f(x)\} . $$
次に、$D$ は $A$ のサブセットであるため、$D \in \mathcal{P}(A)$ になります。ある $a \in A$ に対して $D = f(a)$ があるとします。 $a \in D$ の場合、定義により $D$、$a \notin f(a) = D$ になります。 $a \notin D$ の場合は $a \notin f(a)$、つまり $D$ の定義により $a \in D$ になります。どちらの場合も矛盾が生じます。したがって、$D$ は $f$ の値ではなく、$f$ は全射ではありません。
:::

::: lean thm:cantor-power-set
:::

@fig:cantor-set-d は、4 つの要素からなる集合の証明を示します。各要素 $x$ はサブセット $f(x)$ に送信され、$x$ が独自のサブセットにない場合は $D$ に属します。セット $D$ は、各 $x$ の要素 $x$ で $f(x)$ とは異なります。

::: figure fig:cantor-set-d {fig=f1-cantor-set-d width=0.8}
$A = \{a, b, c, d\}$ から $\mathcal{P}(A)$ への関数 $f$。色付きの要素は、独自の画像に含まれていない要素です: $b \notin \{c\}$ および $c \notin \varnothing$。それらは $D = \{b, c\}$ を形成し、$D$ で終わる矢印はありません。
:::

::: example ex:card-cantor-small (小さな関数の集合 D)
$A = \{1, 2, 3\}$ と $f(1) = \{1, 2\}$、$f(2) = \{1, 3\}$、$f(3) = \{2\}$ とします。次に、$1 \in f(1)$、$2 \notin f(2)$、$3 \notin f(3)$、つまり $D = \{2, 3\}$ です。確かに、$D$ は 3 つの値のどれでもありません。有限集合の場合、$A$ には $n$ 要素があり、$\mathcal{P}(A)$ には $2^n > n$ 要素 (@prop:sets-power-set-size) があるため、この定理は驚くべきことではありません。重要なのは、証明はカウントされないため、すべてのセットで機能するということです。
:::

証明をラッセルのパラドックス (@thm:russell) と比較してください。ラッセルのセット $R$ は、セット $x$ と $x \notin x$ のセットであり、「$R \in R$ は?」という質問です。一貫した答えはありません。カントールのセット$D$は$x$と$x \notin f(x)$のセットで、「$D = f(a)$は？」という疑問が残ります。一貫した答えはありません。ラッセルは 1901 年にカントールの証明を読み、それをすべての集合の集合に適用したときに彼のパラドックスを発見しました。同じ議論は、すべての集合の集合が存在しないことを証明します (@exr:card-no-universal-set)。

## サイズの比較

同数集合は同じサイズを持ちます。あるセットが他のセットと最大でも同じ大きさであるとするには、注入を使用します。

::: definition def:card-at-most (せいぜい同じくらいの大きさ)
単射関数 $A \to B$ がある場合は $A \preceq B$ と書き、$A$ は最大でも $B$ と同じ大きさであると言います。 $A \preceq B$ と $A \not\approx B$ の場合は $A \prec B$ と書き、$A$ は $B$ より小さいと言います。
:::

関係 $\preceq$ は恒等式によって帰納的であり、@prop:comp-injective によって推移的です。 $A \subseteq B$ の場合、包含マップ $a \mapsto a$ により $A \preceq B$ になります。 $A \approx B$の場合は$A \preceq B$。セット $A$ は、$A \preceq \mathbb{N}$ のとき、@prop:countable-iff-injection までに正確に数えられます。有限セットの場合、$A \preceq B$ は @cor:card-pigeonhole による $\lvert A \rvert \leq \lvert B \rvert$ を意味します。

::: corollary cor:card-power-larger (各セットはそのパワーセットより小さい)
各セット$A$、$A \prec \mathcal{P}(A)$。
:::

::: proof
$A$ から $\mathcal{P}(A)$ への関数 $a \mapsto \{a\}$ は、$\{a\} = \{a'\}$ が $a = a'$ を与えるため、単射的です。つまり$A \preceq \mathcal{P}(A)$。 $A$ から $\mathcal{P}(A)$ への全射は全射になりますが、@thm:cantor-power-set はこれを除外します。つまり$A \not\approx \mathcal{P}(A)$。
:::

この結果を何度も繰り返し適用します。
$$ \mathbb{N} \prec \mathcal{P}(\mathbb{N}) \prec \mathcal{P}(\mathcal{P}(\mathbb{N})) \prec \mathcal{P}(\mathcal{P}(\mathcal{P}(\mathbb{N}))) \prec \cdots $$
$\preceq$ の推移性により、このチェーンの各セットの大きさは、最大でも後の各セットと同じになります。それも小さいですか？ $A \prec B$ と $B \prec C$ から $A \preceq C$ が得られますが、$A \approx C$ は $C \approx A \preceq B$ を経て $C \preceq B$ になります。次のセクションのシュレーダー・バーンスタインの定理は $B \approx C$ を与えますが、これは偽です。したがって、チェーンの各セットは後の各セットよりも小さく、無限のセットにはさまざまなサイズが無限に存在します。 @fig:cardinal-ladder が最初のステップを描きます。

::: figure fig:cardinal-ladder {fig=f1-cardinal-ladder width=0.62}
サイズのはしご。以下は有限サイズ $0, 1, 2, \dots$ です。その上の可算セット $\mathbb{N}$、$\mathbb{Z}$、$\mathbb{Q}$ は 1 つのサイズを共有し、$\mathcal{P}(\mathbb{N})$ と $\mathbb{R}$ はより大きなサイズ (@ex:card-reals-power-set) を共有します。各冪集合はステップアップしており、はしごには上部がありません。
:::

::: pitfall pit:card-power-set-map
カントールの定理によれば、$A$ から $\mathcal{P}(A)$ までの関数は全射的ではありません。 $\mathcal{P}(A)$ から $A$ への関数が全射的ではないというわけではありません。空ではない $A$ の場合、$\mathcal{P}(A)$ から $A$ までの多くの射影があります。$a_0 \in A$ を修正し、各 $\{a\}$ を $a$ に送信し、他のサブセットを $a_0$ に送信します。
:::

::: pitfall pit:card-prec-strict
$A \prec B$ は、「全射的ではない $A$ から $B$ への注入がある」以上の意味です。 $\mathbb{N}$ から $\mathbb{N}$ への注入 $n \mapsto n + 1$ は全射ではなく、$\mathbb{N} \not\prec \mathbb{N}$ です。 $A \prec B$ を証明するには、全単射がまったく存在しないことを証明する必要があります。
:::

::: check chk:card-cantor
1. $A = \{1, 2\}$ および $f(1) = \varnothing$、$f(2) = \{1, 2\}$ の場合は、$D$ を検索します。
2. $f \colon \mathbb{N} \to \mathcal{P}(\mathbb{N})$、$f(n) = \{0, 1, \dots, n\}$とします。 $D$ を見つけて、それが $f$ の値ではないことを確認します。
3. なぜ$\mathbb{N} \preceq \mathbb{Q}$なのでしょうか？
:::
