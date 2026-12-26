---
title: 非標準モデル
---

第 8 章では、$\mathfrak{N}$ と同型ではない $\operatorname{Th}(\mathfrak{N})$ のモデルを構築しました。このセクションでは、$\mathsf{PA}$ の公理のみを使用して、この種の可算モデルの次数を求めます。

## 標準要素と非標準要素

::: definition def:pa-standard-element (標準エレメント)
$\mathfrak{M}$ を $\mathsf{PA}$ のモデルとします。 $M$ の要素は、数値の値 $\bar{n}^{\mathfrak{M}}$ である場合は *標準*、それ以外の場合は *非標準* です。標準要素のセットは、$\mathfrak{M}$ の *標準部分* です。モデルに非標準の要素がある場合、そのモデルは *非標準* になります。
:::

::: lean def:pa-standard-element
:::

::: proposition prop:pa-standard-initial (標準パーツは初期セグメントです)
$\mathfrak{M} \models \mathsf{PA}$ にしましょう。

1. マップ $n \mapsto \bar{n}^{\mathfrak{M}}$ は単射的であり、$0$、$S$、$+$、$\cdot$、および $<$ を保持します。
2. $b < \bar{n}^{\mathfrak{M}}$ の場合、$b$ が標準です。各非標準要素は、各標準要素の上にあります。
3. $\mathfrak{M}$ が非標準でない場合に限り、$\mathfrak{M} \cong \mathfrak{N}$。
:::

::: proof
パート1は@prop:pa-numeralsです。パート 2 では、$b$ は、@prop:pa-numerals のパート 3 による $\bar{0}, \dots, \overline{n - 1}$ の値の 1 つです。 $c$ が非標準で、$n \in \mathbb{N}$ の場合、$c \neq \bar{n}^{\mathfrak{M}}$、$c < \bar{n}^{\mathfrak{M}}$ は $c$ を標準とします。つまり、@prop:pa-orderのパート2による$\bar{n}^{\mathfrak{M}} < c$。パート 3 の場合: 各要素が標準の場合、パート 1 のマップがオンになるため、同型写像になります。 $h \colon \mathfrak{N} \to \mathfrak{M}$ が同型であれば、$n$ の帰納法により $h(n) = \bar{n}^{\mathfrak{M}}$ となるため、各要素は標準になります。
:::

したがって、$\mathsf{PA}$ のモデルは $\mathbb{N}$ のコピーから始まり、その非標準要素があれば、このコピーの上にあります。コンパクトさによって存在します。

::: theorem thm:pa-nonstandard-exists (標準外のモデルが存在します)
$T$ を、$\mathfrak{N}$ で真となる $\mathcal{L}_A$ の文のセット、たとえば $\mathsf{PA}$ または $\operatorname{Th}(\mathfrak{N})$ とします。次に、$T$ には可算非標準モデルがあります。
:::

::: proof
これは、$\operatorname{Th}(\mathfrak{N})$ の代わりに $T$ を使用した @prop:lsk-nonstandard-n の証明です。定数 $c$ を追加し、$T' = T \cup \{ \bar{n} < c : n \in \mathbb{N} \}$ とします。 $T'$ の有限部分では、$n \leq m$ についてのみ $\bar{n} < c$ について言及しており、$c = m + 1$ を含む $\mathfrak{N}$ はそのモデルです。 @thm:lsk-compactness と @cor:henk-countable-model により、$T'$ は可算モデルになります。この中で、$c$ は各標準要素の上にあるため、非標準です。
:::

::: lean thm:pa-nonstandard-exists
:::

## ブロック

$\mathsf{PA}$の非標準モデル$\mathfrak{M}$を修正しました。非標準要素 $c$ は $\bar{n}$ より上であるため、Q8 および @prop:pa-add-commutative、要素 $d$ の $c = d + \bar{n}$ により、キャンセルによって一意になります。 $d$の場合は$c - \bar{n}$と書きます。一部の $n \in \mathbb{N}$ の $b = a + \bar{n}$ または $a = b + \bar{n}$ の場合は、$a \sim b$ と書き込みます。2 つの要素は有限の距離離れています。 $\sim$ のクラスは、$\mathfrak{M}$ の *ブロック* です。

::: lemma lem:pa-blocks (ブロック)
$\mathfrak{M}$を$\mathsf{PA}$の非標準モデルとする。

1. $\sim$ は同値関係であり、標準部分はそのクラスの 1 つです。
2. $c$ を非標準とします。 $k \geq 0$ のマップ $k \mapsto c + \bar{k}$ および $k < 0$ の $k \mapsto c - \overline{(-k)}$ は、$(\mathbb{Z}, <)$ から $c$ のブロックへの次数の同型写像です。
3. $a < b$ と $a \not\sim b$ の場合、各 $a' \sim a$ と各 $b' \sim b$ の $a' < b'$。
:::

::: proof
1. $a = a + \bar{0}$、定義は対称であり、結合性による $(a + \bar{m}) + \bar{n} = a + \overline{m + n}$ と @prop:pa-numerals です。標準エレメントは$0 + \bar{n}$です。
2. マップは @prop:pa-order のパート 5 の順序を維持しています。各 $b \sim c$ は $c + \bar{n}$ または $c - \bar{n}$ であるため、マップはオンになります。 @prop:pa-order のパート 3 では、$c + \bar{k}$ と $c + \overline{k + 1} = S(c + \bar{k})$ の間に厳密に存在する要素はありません。
3. まず、$n$ごとに$a + \bar{n} < b$。それ以外の場合は $a < b \leq a + \bar{n}$、つまり $b = a + S(z)$ と $S(z) \leq \bar{n}$。次に、@prop:pa-standard-initial、$a \sim b$では$S(z)$が標準となります。現在、一部の $m$ および $n$ の $a' \leq a + \bar{m}$ および $b' \geq b - \bar{n}$ ですが、$b$ は別のブロックの $a$ の上にあるため非標準です。 $b - \bar{n} \leq a + \bar{m}$ の場合は、$b \leq a + \overline{m + n}$ が除外されます。ということで$a' \leq a + \bar{m} < b - \bar{n} \leq b'$。
:::

パート 3 によって、ブロックは順序付けされます。すべての要素がそうである場合、あるブロックは別のブロックの下にあります。標準パーツは最小ブロックです。 @fig:pa-z-blocks は、非標準要素とその周囲の 2 つのブロックを示しています。

::: figure fig:pa-z-blocks {fig=f2-pa-z-blocks width=0.95}
非標準モデルの 3 つのブロック。 $c$ のブロックには、$\mathbb{Z}$ のコピーである $\dots, c - 1, c, c + 1, \dots$ が含まれています。その下には $d$ のブロック ($c = d + d$ または $c = d + d + 1$) があり、その上には $c + c$ のブロックがあります。それらの 2 つの間には無限に多くのブロックが存在します。
:::

## 注文タイプ

$\mathbb{Q} \times \mathbb{Z}$ が $p < p'$ のとき $(p, k) < (p', k')$、または $p = p'$ と $k < k'$ の順序になるようにします。これは、有理数ごとの $\mathbb{Z}$ のコピーであり、$\mathbb{Q}$ の順序でコピーされます。 $\mathbb{N} + \mathbb{Q} \times \mathbb{Z}$ を最初に $\mathbb{N}$、その上に $\mathbb{Q} \times \mathbb{Z}$ がある順序とします。

::: theorem thm:pa-order-type (可算非標準モデルの次数タイプ)
$\mathfrak{M}$ を $\mathsf{PA}$ の可算非標準モデルとする。したがって、$(M, <^{\mathfrak{M}})$ は $\mathbb{N} + \mathbb{Q} \times \mathbb{Z}$ と同型です。
:::

::: proof
標準部品以外のブロックを上記のように並べたセットを $B$ とします。それは可算であり、空ではありません。これがエンドポイントのない高密度の注文であることを示します。

*最小ブロックはありません。* $c$ を非標準とします。一部の $d$ については、@prop:pa-division、$c = d + d$、または $c = d + d + \bar{1}$。この場合、標準要素の合計が標準であるため、$d$ は非標準になります。 $d \sim c$ の場合、一部の $n$ については $c = d + \bar{n}$、キャンセルすると $d = \bar{n}$ または $d + \bar{1} = \bar{n}$ になります。どちらも$d$を標準としています。したがって、$d$ のブロックは $c$ のブロックの下にあります。

*最大のブロックはありません。 * $c + c = c + \bar{n}$ の場合、キャンセルにより $c = \bar{n}$。したがって、$c + c \not\sim c$、$c + c$ のブロックは $c$ のブロックの上にあります。

*密度。* $a < b$ を異なる非標準ブロックに置き、$b = a + e$ にします。 $e$ は $a \not\sim b$ なので規格外です。 $e = f + f$ または $e = f + f + \bar{1}$ と書いて、$d = a + f$ とします。最初のステップと同様、$f$ は規格外です。現在は $d = a + f$、そして $b = d + f$ または $b = d + f + \bar{1}$ です。したがって、$d$ は $a$ の上に非標準の距離、$b$ の下に非標準の距離にあり、そのブロックは厳密にそれらの間にあります。

カントールの定理 (@thm:dfn-cantor) により、同型写像 $g \colon (\mathbb{Q}, <) \to B$ が存在します。各 $p \in \mathbb{Q}$ のブロック $g(p)$ 内の要素 $c_p$ を選択します。 $n \in \mathbb{N}$ を $\bar{n}^{\mathfrak{M}}$ に送信し、$(p, k)$ を @lem:pa-blocks のパート 2 で指定された $g(p)$ の要素に $c = c_p$ で送信します。各要素が 1 つのブロック内に存在するため、このマップは全単射です。各ブロック内の順序は @lem:pa-blocks によって維持され、ブロック間の順序は $g$ の選択によって維持されます。
:::

証明では、$\bar{2}$ による加算、順序、除算の法則によってのみ $\mathsf{PA}$ を使用します。不可算モデルの場合、ブロックは依然としてエンドポイントのない密な順序を形成しますが、もはや $\mathbb{Q}$ のコピーではありません。

::: check chk:pa-nonstandard
1. $c$ を非標準とします。 $c - \bar{1}$ が規格外であることを示します。少なくとも規格外の要素はありますか?
2. @thm:pa-order-type の証明では、なぜ 2 つの標準要素の合計が標準となるのですか?
3. $c$ を非標準とします。 $c$ と $c \cdot c$ は同じブロック内にありますか?
:::
