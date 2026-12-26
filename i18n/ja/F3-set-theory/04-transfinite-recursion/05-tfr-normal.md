---
title: 通常の関数と固定小数点
---

再帰によって定義される順序数に関する多くの関数には 2 つの特性があります。それらは厳密に増加し、限界では以前の値の最高値を取得します。このような関数には固定点があり、その固定点は本の残りの部分でも頻繁に登場します。第 5 章の $\varepsilon$ 番号は $\alpha \mapsto \omega^\alpha$ の固定点であり、第 9 章では、通常の関数の固定点は閉じた無制限の集合を与えます。

## 通常の機能

::: definition def:tfr-normal (正常な機能)
順序数から順序数へのクラス関数 $f$ は、**通常の関数**です。
1. 厳密に増加しています: $\alpha < \beta$ は $f(\alpha) < f(\beta)$ を意味します。
2. それは連続です: 各極限順序数 $\lambda$ に対して $f(\lambda) = \sup_{\beta < \lambda} f(\beta)$。
:::

::: lean def:tfr-normal
:::

連続という言葉には理由があります。順序数上の順序トポロジーでは、条件 2 は通常の意味での連続性です。 @fig:tfr-normal は、正規関数のモデルを実線上に描画します。これは、対角線上または対角線上に、ジャンプのない増加するグラフです。

::: figure fig:tfr-normal {fig=f3-tfr-normal width=0.6}
実線上に描かれた正規関数 $f$ のモデル。カラーのグラフは上昇しており、ジャンプはありません。 @ex:tfr-increasing によって、それは対角線の $y = \alpha$ の上または上にあります。 $f(\beta) = \beta$ の固定点で対角線に接触します。
:::

::: example ex:tfr-normal-examples (正常かどうか)
1. 各順序数 $\gamma$ について、@ex:tfr-ordinal-sum のマップ $\alpha \mapsto \gamma + \alpha$ は正規です。リミットルールにより連続です。厳密には $\beta$ で @prop:tfr-induction-three ずつ増加しています。すべての $\alpha < \beta$ に対する $\gamma + \alpha < \gamma + \beta$ というステートメントは、$0$ にも当てはまります。 $\gamma + \beta < (\gamma + \beta) + 1$ から $\beta + 1$ に渡され、各 $\alpha < \lambda$ には $\alpha + 1 < \lambda$ と $\gamma + \alpha < \gamma + (\alpha + 1) \le \gamma + \lambda$ があるため、制限値 $\lambda$ に渡されます。
2. 後継マップ $\alpha \mapsto \alpha + 1$ は厳密に増加していますが、正常ではありません。限界値は $\omega$、$\sup_{n < \omega} (n + 1) = \omega$、$\omega$ の値は $\omega + 1$ です。
3. ID $\alpha \mapsto \alpha$ は正規であり、各順序数は固定小数点です。
:::

@ex:tfr-increasingにより、通常の関数$f$は$\alpha$ごとに$\alpha \le f(\alpha)$を持ちます。固定点は、グラフが対角線と交わる $f(\beta) = \beta$ を持つ順序数 $\beta$ です。

## 不動点定理

::: theorem thm:tfr-fixed-point (通常関数の修正点)
$f$ を正規関数、$\alpha$ を順序数とします。
1. 順序数 $\beta = \sup_{n < \omega} f^n(\alpha)$ は $f$ の固定点であり、最小固定点 $\ge \alpha$ です。
2. $f$ の空でない固定点の集合の上限は固定点です。

したがって、$f$ の不動点は上限のないクラスを形成し、集合の至高性の下で閉じられます。
:::

::: lean thm:tfr-fixed-point
:::

これがパート 1 の証明のアイデアであり、@fig:tfr-fixed-point-chain がそれを描きます。 $\alpha \le f(\alpha) \le f^2(\alpha) \le \dots$ の繰り返しにより、@ex:tfr-increasing ずつ上昇します。そのうちの 2 つが等しい場合 (たとえば $f^{n+1}(\alpha) = f^n(\alpha)$)、$f^n(\alpha)$ は固定小数点となり、シーケンスはそこで停止します。そうでない場合、反復回数は厳密に増加し、その最高値 $\beta$ が制限となります。継続性により得られるもの
$$ f(\beta) = \sup_{\gamma < \beta} f(\gamma) = \sup_{n < \omega} f(f^n(\alpha)) = \sup_{n < \omega} f^{n+1}(\alpha) = \beta . $$
各 $\gamma < \beta$ がいくつかの $f^n(\alpha)$ の下にあるため、中間の等式が成り立ちます。 @exr:tfr-fixed-point-proof では、詳細を確認して、$\beta$ が $\alpha$ 以上の最小不動点であることを証明し、パート 2 を証明します。

::: figure fig:tfr-fixed-point-chain {fig=f3-tfr-fixed-point-chain width=0.62}
実線上のモデルでは、$\alpha$、$f(\alpha)$、$f(f(\alpha))$などの反復が、$f$のグラフと対角線の間の階段として描かれます。反復は上昇し、グラフが対角線 $f(\beta) = \beta$ と交わる最高値 $\beta$ に向かって集まります。
:::

定理のパート 2 では、固定点のセットの上限が必要です。固定小数点はセットを形成しません。パート 1 では各順序数の上に固定小数点が 1 つあるため、@prop:wo-bounded によって適切なクラスを形成します。

## $\alpha \mapsto \omega + \alpha$ の最初の固定点

$f(\alpha) = \omega + \alpha$ とします。これは、@ex:tfr-normal-examples による通常の関数です。その最小不動点は、@thm:tfr-fixed-point による $\beta = \sup_n f^n(0)$ です。反復は次のとおりです
$$ 0 , \quad \omega , \quad \omega + \omega = \omega \cdot 2 , \quad \omega + \omega \cdot 2 = \omega \cdot 3 , \quad \dots $$
ここで、$\omega \cdot k$ は、第 3 章と同様に、$\omega$ の $k$ コピーを順番に並べる順序タイプであり、$\omega + \omega \cdot k = \omega \cdot (k + 1)$ は、先頭にもう 1 つコピーされます。ということで$\beta = \sup_k \omega \cdot k$。平面図 @fig:wo-lex-plane では、$\omega \cdot k$ は最初の $k$ 行の点の集合であり、最高値は辞書順での $\omega \times \omega$ のすべて、順序数 $\omega^2$ です。

したがって、$\omega + \beta = \beta$ の最小順序数は $\beta = \omega^2$ です。これより小さい順序数は固定小数点ではありません。 $\gamma < \omega^2$ とし、$\gamma < \omega \cdot (k + 1)$ の最小数を $k$ とします。それから$\omega \cdot k \le \gamma$、そして$f$が増えていくと$f(\gamma) \ge f(\omega \cdot k) = \omega \cdot (k + 1) > \gamma$になります。第 5 章の算術を使用すると、$f$ の固定点が順序数 $\beta \ge \omega^2$ とまったく同じであることがわかります。

::: check chk:tfr-normal
1. $\alpha \mapsto \alpha + 2$は普通ですか？ $\alpha < \omega$は$f(\alpha) = \alpha$、$\alpha \ge \omega$は$f(\alpha) = \alpha + 1$のマップが普通ですか？
2. $f(\alpha) = \omega + \alpha$ の場合、$n \le 3$ の反復 $f^n(1)$ を計算します。彼らの最高値は何ですか？
3. 反復が厳密に増加する場合、なぜ $\beta = \sup_n f^n(\alpha)$ が限界順序になるのでしょうか?
:::
