---
title: 掛け算
---

自然数の場合、$m \cdot n$ は $m$ に $n$ 回加算したものです。順序数の場合、$\alpha \cdot \beta$ は、$\alpha$ を $\beta$ 回加算したもので、各極限に上限があります。 $\alpha \cdot \beta$ の注文タイプは、$\alpha$ の $\beta$ コピーの行です。

## 定義

::: definition def:oar-multiplication (順序乗算)
順序数 $\alpha$ および $\beta$ の場合、積 $\alpha \cdot \beta$ は $\beta$ の再帰によって定義されます。

1. $\alpha \cdot 0 = 0$;
2. $\alpha \cdot (\beta + 1) = \alpha \cdot \beta + \alpha$;
3. 極限順序数 $\lambda$ の場合は $\alpha \cdot \lambda = \sup \{\alpha \cdot \beta : \beta < \lambda\}$。

この演算は **順序乗算** です。
:::

::: lean def:oar-multiplication
:::

加算に関しては、@thm:tfr-recursion は関数 $\beta \mapsto \alpha \cdot \beta$ を与えます。自然数の場合、定義は通常の積です。ケース 2 では $\alpha \cdot 1 = \alpha$ と $\alpha \cdot 2 = \alpha + \alpha$ が得られるため、第 3 章の名前 $\omega \cdot 2$ は合計 $\omega + \omega$ になります。ケース 3 が与えるもの

$$
2 \cdot \omega = \sup \{2 \cdot n : n < \omega\} = \sup \{0, 2, 4, \dots\} = \omega 。
$$

したがって、$2 \cdot \omega = \omega$、$\omega \cdot 2 = \omega + \omega > \omega$、および乗算は可換ではありません。

## 注文タイプとしての製品

::: definition def:oar-ordered-product (ご注文商品)
$A$ と $B$ を線形次数とします。 *ご注文商品* $A \otimes B$は、ご注文の$A \times B$とセットになっております。

$$
(a, b) < (a', b') \iff b < b'、 \text{ または } b = b' \text{ および } a < a' 。
$$
:::

::: lean def:oar-ordered-product
:::

この順序では、最初に 2 番目の座標が比較されます。したがって、$A \otimes B$ は、$A$ のコピーの行であり、$b \in B$ ごとに $A \times \{b\}$ が $B$ の順序で 1 つずつコピーされます。これは第 3 章の辞書編集順であり、2 つの座標が逆の順序で読み取られます。 $A$ と $B$ が適切な順序であれば、@prop:wo-lex-product を $B \times A$ に適用すると、$A \otimes B$ も適切な順序になります。

::: proposition prop:oar-mul-type (注文タイプの製品)
正常な注文の $A$ および $B$ の場合、

$$
\operatorname{type}(A \otimes B) = \operatorname{type}(A) \cdot \operatorname{type}(B)。
$$ {#eq:oar-mul-type}
:::

::: proof
@prop:oar-add-type と同様に、$\beta$ の帰納法によって順序数 $\alpha$ と $\beta$ を処理するだけで十分です。

1. セット $\alpha \otimes 0$ は空で、タイプ $0$ です。
2. $\alpha \otimes (\beta + 1)$ の順序は、$\alpha \otimes \beta$ の後に、$\alpha$ のもう 1 つのコピー $\alpha \times \{\beta\}$ が続きます。したがって、@prop:oar-add-type と仮説による $\alpha \cdot \beta + \alpha$ 型の $(\alpha \otimes \beta) \oplus \alpha$ と同型です。
3. 制限 $\lambda$ の場合、$\alpha \otimes \beta$ と $\beta < \lambda$ のセットは $\alpha \otimes \lambda$ の初期セグメントであり、それらの和集合は $\alpha \otimes \lambda$ です。 @lem:oar-unionを適用します。
:::

::: lean prop:oar-mul-type
:::

紹介の2製品はこんな感じ。オーダー $2 \otimes \omega$ は、点のペアの $\omega$ コピーです。つまり、最初の点があり、最後の点がない行で、各点には次の点 ($\omega$ のコピー) があります。命令 $\omega \otimes 2$ は、$\omega$ の 2 つのコピーを順番に並べたものです。 @fig:oar-omega-times-two は 2 つの行を示します。

::: figure fig:oar-omega-times-two {fig=f3-oar-omega-times-two width=0.9}
製品$2 \cdot \omega$および$\omega \cdot 2$。最初の行はペアの $\omega$ コピー (ペアは括弧で囲まれています)、これも $\omega$ のコピーです。 2 行目は $\omega$ の 2 つのコピーです。 2 番目のコピーの最初のポイントの下には無限に多くのポイントがあります。
:::

## 乗算の法則

::: proposition prop:oar-mul-laws (乗算の法則)
すべての順序数 $\alpha$、$\beta$、および $\gamma$ の場合:

1. $0 \cdot \alpha = 0$ および $1 \cdot \alpha = \alpha = \alpha \cdot 1$;
2. $(\alpha \cdot \beta) \cdot \gamma = \alpha \cdot (\beta \cdot \gamma)$;
3. $\alpha \cdot (\beta + \gamma) = \alpha \cdot \beta + \alpha \cdot \gamma$ (左分配);
4. $\alpha > 0$ および $\beta < \gamma$ の場合は、$\alpha \cdot \beta < \alpha \cdot \gamma$。
5. $\alpha > 0$ および $\alpha \cdot \beta = \alpha \cdot \gamma$ の場合は、$\beta = \gamma$。
6. $\beta \le \gamma$の場合は$\beta \cdot \alpha \le \gamma \cdot \alpha$。
7. $\alpha \cdot \beta = 0$ の場合は、$\alpha = 0$ または $\beta = 0$。
8. 空ではない順序数の集合 $S$ の場合、$\alpha \cdot \sup S = \sup \{\alpha \cdot \beta : \beta \in S\}$。
:::

::: proof
@prop:oar-mul-type と @prop:oar-add-laws の方法を使用します。

1. セット $0 \times \alpha$ は空で、$1 \otimes \alpha$ および $\alpha \otimes 1$ は $\alpha$ のコピーです。
2. マップ $((a, b), c) \mapsto (a, (b, c))$ は、$(\alpha \otimes \beta) \otimes \gamma$ の $\alpha \otimes (\beta \otimes \gamma)$ への同型写像です。どちらの順序も最初に $c$ を比較し、次に $b$、次に $a$ を比較します。
3. 順序 $\alpha \otimes (\beta \oplus \gamma)$ は、$\alpha$ のコピーの行です。最初は $\beta$ の各要素に 1 つ、次に $\gamma$ の各要素に 1 つです。つまり、同型までの $(\alpha \otimes \beta) \oplus (\alpha \otimes \gamma)$ です。
4. $a_0 = 0$ を $\alpha$ の最小要素とします。 $\beta < \gamma$ の場合、$\alpha \otimes \beta$ は、$(0, \beta)$ の下の $\alpha \otimes \gamma$ の適切なセグメントです。 @prop:oar-add-laws のパート 3 と同様に終了します。
5. これは、加算の左キャンセルと同様に、パート 4 から続きます。
6. $\beta \times \alpha$ の恒等マップは、$\beta \otimes \alpha$ から $\gamma \otimes \alpha$ への増加マップです。 @lem:oar-embedを適用します。
7. 積セット $\alpha \times \beta$ は、因子の 1 つが空の場合にのみ空になります。
8. $\alpha = 0$ の場合は両側が $0$ です。 $\alpha > 0$ の場合は、証明のパート 3 の代わりにパート 4 を使用して、@prop:oar-add-laws のパート 7 を繰り返します。
:::

::: lean prop:oar-mul-laws
:::

したがって、$\beta \mapsto \alpha \cdot \beta$ は $\alpha > 0$ の通常の関数です。自然数の 3 つの法則は成り立ちません。 $2 \cdot \omega \ne \omega \cdot 2$ のように、可換性は失敗します。右キャンセルは$1 \cdot \omega = 2 \cdot \omega$のように失敗します。そして、正しい分配は失敗します。

$$
(\omega + 1) \cdot 2 = (\omega + 1) + (\omega + 1) = \omega + (1 + \omega) + 1 = \omega + \omega + 1 = \omega \cdot 2 + 1 、
$$

$\omega \cdot 2 + 1 \cdot 2 = \omega \cdot 2 + 2$の間。中間のステップでは結合性と $1 + \omega = \omega$ を使用します。 $(\omega + 1) \otimes 2$ の順序では、$\omega + 1$ の最初のコピーの追加ポイントが $\omega$ の 2 番目のコピーの前に落ち、そこで吸収されます。 @fig:oar-not-right-distributive がこれを示しています。

::: figure fig:oar-not-right-distributive {fig=f3-oar-not-right-distributive width=0.9}
正しい分配は失敗します。最初の行は $(\omega + 1) \cdot 2$ で、$\omega + 1$ の 2 つのコピーです。最初のコピーの追加ポイント (塗りつぶし) は、$\omega$ の 2 番目のコピーの開始位置にあり、最後の追加ポイントのみが最後に残ります。 2 行目は $\omega \cdot 2 + 2$ で、$\omega$ の両方のコピーの後に 2 ポイントがあります。
:::

::: check chk:oar-multiplication
1. $3 \cdot \omega$、$\omega \cdot 3$、および $(\omega \cdot 3) \cdot \omega$ を計算します。
2. 左分布を使用して、合計として $\omega \cdot (\omega + 2)$ を書き込みます。
3. 上の表示の吸収を使用して、$(\omega + 2) \cdot 3$ を計算します。
:::
