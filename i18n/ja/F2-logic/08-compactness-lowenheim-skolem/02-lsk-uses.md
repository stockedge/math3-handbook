---
title: コンパクトさを活かした使い方
---

このセクションでは、@sec:lsk-compactness のパターンを 4 回適用します。最初の 2 つの結果は宇宙ほどの大きさです。 3 番目は、文を特性 $0$ のフィールドから大きな素数特性のフィールドに移動します。 4 番目は、自然数ではない算術の真の文のモデルを構築します。

## 有限モデルと無限モデル

::: proposition prop:lsk-large-finite-models (大規模な有限モデルは無限モデルを与える)
$T$ を、各 $n$ に対して少なくとも $n$ 要素を持つ $T$ の有限モデルが存在するような文のセットとする。次に、$T$ には無限モデルがあります。
:::

::: proof
$T' = T \cup \{\lambda_n : n \geq 1\}$ とし、文 $\lambda_n$ または @prop:fol-at-least-n とします。 $T'$ の有限サブセット $T_0$ には、ある制限された $m$ までの $n$ についてのみ $\lambda_n$ が含まれます。仮説によれば、$T$ は少なくとも $m$ 要素を持つ有限モデルを持ち、@prop:fol-at-least-n までに各 $n \leq m$ について $\lambda_n$ を満たします。ということで$T_0$という機種になります。 @thm:lsk-compactness、$T'$にはモデル$\mathfrak{A}$があります。 $T$のモデルであり、$\lambda_n$のそれぞれを満たすので、@prop:fol-at-least-nのパート3までにその宇宙は無限大です。 @fig:lsk-finite-modelsは@ex:lsk-infiniteの場合を示します。
:::

::: lean prop:lsk-large-finite-models
:::

::: figure fig:lsk-finite-models {fig=f2-lsk-finite-models width=0.95}
@ex:lsk-infinite理論のモデル。その有限モデルには、$2$、$4$、$6$、$\dots$ 要素がペアで含まれています。 $T \cup \{\lambda_n : n \geq 1\}$ の有限のサブセットは有限個の $\lambda_n$ に名前を付け、有限モデルの 1 つがそれらを満たします。右側は、@prop:lsk-large-finite-models が与える無限モデルで、無限に多くのペアがあります。
:::

@fig:lsk-finite-models は、@ex:lsk-infinite の理論の証明を示します。その結果、「有限」は一次論理では、一文でも多くでも言えなくなります。

::: proposition prop:lsk-finite-not-axiomatizable (有限性は一次ではない)
$\mathcal{L}$ を言語とします。モデルがまさに有限宇宙の $\mathcal{L}$ 構造である $\mathcal{L}$ の文のセット $T$ はありません。モデルが無限の宇宙の構造そのものである単一の文はありません。
:::

::: proof
$T$ のモデルが有限構造であると仮定します。各 $n$ について、$n$ 要素と $\mathcal{L}$ のシンボルの解釈を含む構造が、$T$ のモデルになります。 @prop:lsk-large-finite-models により、$T$ は無限モデルを持ち、仮説に矛盾します。次に文 $\sigma$ のモデルが無限構造であると仮定します。したがって、$\{\neg \sigma\}$ のモデルは有限構造であり、最初の部分で除外されます。
:::

::: lean prop:lsk-finite-not-axiomatizable
:::

つまり、集合 $\{\lambda_n : n \geq 1\}$ は「無限」と表現しますが、その有限部分は存在しません。有限モデルのない理論でも、それぞれの有限サイズについて何かが言えるかもしれません。これは @prop:lsk-large-finite-models の内容です。理論の有限モデルは、あるサイズで停止するか、理論に無限モデルもあります。

## 標数 0 および標数 p のフィールド

定数シンボル $0$ および $1$、単項関数シンボル $-$、および二項関数シンボル $+$ および $\cdot$ を持つ $\mathcal{L}_{\mathrm{ring}} = \{0, 1, +, -, \cdot\}$ とします。場の公理はこの言語の文です。 $F$ を次の文のセットとし、$+(x, y)$ の場合は $x + y$ などとします。
$$ \forall x \, \forall y \, \forall z \, ((x + y) + z = x + (y + z)), \quad \forall x \, \forall y \, (x + y = y + x), \quad \forall x \, (x + 0 = x), \quad \forall x \, (x + (-x) = 0), $$
$$ \forall x \, \forall y \, \forall z \, ((x \cdot y) \cdot z = x \cdot (y \cdot z)), \quad \forall x \, \forall y \, (x \cdot y = y \cdot x), \quad \forall x \, (x \cdot 1 = x), $$
$$ \forall x \, \forall y \, \forall z \, (x \cdot (y + z) = x \cdot y + x \cdot z), \quad \neg (0 = 1), \quad \forall x \, (\neg (x = 0) \to \exists y \, (x \cdot y = 1)) . $$
$F$ のモデルはフィールドであり、$0$、$1$、否定、和、積を含む各フィールドは $F$ のモデルです。 $n \geq 1$ の場合、$\chi_n$ を $n$ 用語 $1$ を含む文 $1 + 1 + \cdots + 1 = 0$ とします。フィールドは、素数 $p$ が $\chi_p$ を満たす場合は *特性* $p$ を持ち、各 $n \geq 1$ で $\neg \chi_n$ を満たす場合は *特性* $0$ を持ちます。フィールド内で、$\chi_n$ を伴う最小の $n$ が存在する場合、それは素数になります。 $n = ab$ と $a, b < n$ の場合、$a \cdot 1$ と $b \cdot 1$ の積は $n \cdot 1 = 0$ になりますが、積 $0$ ではフィールドに 2 つの非ゼロ要素がありません。したがって、各フィールドには特性 $0$ または主要な特性があります。項目 $\mathbb{Q}$ は特性 $0$ を持ち、素数 $p$ を法とする整数は特性 $p$ の項目 $\mathbb{F}_p$ を形成します。

::: proposition prop:lsk-char-p (特性0から特性大まで)
特性 $0$ の各フィールドで真となる $\mathcal{L}_{\mathrm{ring}}$ の文を $\sigma$ とする。次に、素数 $p > N$ ごとに、特性 $p$ の各フィールドで $\sigma$ が true となるような数 $N$ があります。
:::

::: proof
特性 $0$ のフィールドは $F \cup \{\neg \chi_n : n \geq 1\}$ のモデルです。つまり、$F \cup \{\neg \chi_n : n \geq 1\} \models \sigma$。 @cor:lsk-compactness-consequence によって、同じ結果を持つ有限のサブセットが存在し、一部の $N$ の $F \cup \{\neg \chi_n : n \leq N\}$ に含まれます。 $K$ を特性 $p > N$ のフィールドとする。次に、$K$ の $\chi_n$ を含む最小の $n$ は $p$ であるため、$K$ は各 $n \leq N$ の $\neg \chi_n$ を満たします。つまり、$K$は$F \cup \{\neg \chi_n : n \leq N\}$、$K \models \sigma$のモデルになります。
:::

::: lean prop:lsk-char-p
:::

逆は失敗します。文
$$ \exists x \, \exists y \, (x \cdot x + y \cdot y + 1 = 0) $$
主特性 $p$ の各フィールドで true です。実際、$\mathbb{F}_p$ はそのようなフィールドに含まれており、$\mathbb{F}_p$ では、奇数 $p$ の場合、$(p + 1)/2$ の 2 乗 $x^2$ と $(p + 1)/2$ の値 $-1 - y^2$ がすべて異なることはできません。 $p = 2$ の場合は、$x = 1$ と $y = 0$ を使用します。しかし、$x^2 + y^2 + 1 > 0$ の $\mathbb{Q}$ では文は誤りです。 @exr:lsk-compute は、この種のデータをさらに提供します。

## 非標準的な算術モデル

定数シンボル $0$、単項関数シンボル $S$、2 つの二項関数シンボル、および二項関係シンボルを持つ $\mathcal{L}_A = \{0, S, +, \cdot, <\}$ とします。 $\mathfrak{N}$ を、ユニバース $\mathbb{N}$、数値 $0$、マップ $n \mapsto n + 1$、和、積、通常の順序を持​​つ $\mathcal{L}_A$ 構造とします。各 $n \in \mathbb{N}$ の *数字* $\bar{n}$ は、$n$ シンボル $S$ を含む閉じた項 $S(S(\cdots S(0) \cdots))$ であり、$\mathfrak{N}$ の値は $n$ です。構造 $\mathfrak{A}$ の場合、$\mathfrak{A}$ の *理論* は、$\mathfrak{A}$ 内のすべての文が真である集合 $\operatorname{Th}(\mathfrak{A})$ です。したがって、$\operatorname{Th}(\mathfrak{N})$ は算術の真の文のセットです。

::: definition def:lsk-nonstandard-model (非標準モデル)
算術の **非標準モデル** は、$\mathfrak{N}$ と同型ではない $\operatorname{Th}(\mathfrak{N})$ のモデルです。
:::

::: proposition prop:lsk-nonstandard-n (標準外のモデルが存在します)
各 $n \in \mathbb{N}$ に $\bar{n}^{\mathfrak{M}} <^{\mathfrak{M}} c$ となるような要素 $c$ を持つ $\operatorname{Th}(\mathfrak{N})$ のモデル $\mathfrak{M}$ があります。このような $\mathfrak{M}$ はそれぞれ非標準モデルであり、可算的に選択できます。
:::

::: proof
新しい定数シンボル $c$ を $\mathcal{L}_A$ に追加し、$T = \operatorname{Th}(\mathfrak{N}) \cup \{\bar{n} < c : n \in \mathbb{N}\}$ とします。 $T$ の有限サブセットには、$n$ から一部の $m$ までの $\bar{n} < c$ が含まれます。 $m + 1$ として解釈される $c$ を含む構造 $\mathfrak{N}$ は、サブセットのモデルです。 @thm:lsk-compactness により、$T$ はモデルを持ち、言語は可算であるため、@cor:henk-countable-model により可算モデルを持ちます。 $c$ の解釈を忘れて、要素 $c^{\mathfrak{M}}$ を $c$ として、結果を $\mathfrak{M}$ と呼びます。

$h$ が $\mathfrak{N}$ から $\mathfrak{M}$ への同型写像であるとします。 $n$、$h(n) = \bar{n}^{\mathfrak{M}}$: $h(0) = 0^{\mathfrak{M}}$、および $h(n + 1) = S^{\mathfrak{M}}(h(n))$ の帰納法により。したがって、$\mathfrak{M}$ の各要素は数値の値になります。しかし、$c$ はそうではありません。$c = \bar{n}^{\mathfrak{M}}$ の場合、$\bar{n}^{\mathfrak{M}} <^{\mathfrak{M}} \bar{n}^{\mathfrak{M}}$ ですが、$\mathfrak{N}$ では $\neg (\bar{n} < \bar{n})$ が真になり、$\mathfrak{M}$ でも同様です。
:::

モデル $\mathfrak{M}$ は、算術の各真の文を満たします。たとえば、$\forall x \, (x = 0 \vee \exists y \, (x = S(y)))$ は $\mathfrak{N}$ で true であるため、$c$ には $\mathfrak{M}$ の先行要素があり、その先行要素は再びすべての数字の上にあります。 「$<$ は要素 $0$ が最小の線形順序であり、$S(x)$ は $x$ の次の要素である」という文も成り立ちます。第 10 章では、そのようなモデルの順序を検討します。すべての真の文のセットでも、$\mathbb{N}$ は除外されません。

::: check chk:lsk-uses
1. 線形次数の理論には、それぞれの有限サイズのモデルがあります。 @prop:lsk-large-finite-modelsは何を与えますか?このようなモデルを以前からご存知でしたか？
2. $\sigma$ を $\forall x \, (x + x = 0 \to x = 0)$ とします。特徴的な$0$の各分野は本当ですか？ $\mathbb{F}_p$ ではどの素数 $p$ が当てはまりますか? @prop:lsk-char-pと比較してください。
3. @prop:lsk-nonstandard-nの型式$\mathfrak{M}$において、$c + c$は全ての数字の上にありますか？ $d + d = c$ または $d + d = S(c)$ を含む要素 $d$ はありますか? $\mathfrak{N}$ で true という文を使用します。
:::
