---
title: 米田補題
---

ホム関手からの自然な変換は大きなオブジェクトのように見えます。つまり、カテゴリのすべてのオブジェクトにマップがあり、すべての射に正方形が含まれています。このセクションでは、それが 1 つの要素であることを示します。結果は **米田補題** です。証明は、@thm:yon-cayley の証明と同様に、要素 $1_X$ の後に 1 つの正方形をたどります。

## 補題

$F$ を $\mathcal{C}$ のプレシーフとし、$X$ をオブジェクトとします。自然な変換 $\alpha \colon \operatorname{Hom}(-, X) \Rightarrow F$ にはコンポーネント $\alpha_X \colon \operatorname{Hom}(X, X) \to F(X)$ があり、$\operatorname{Hom}(X, X)$ には特別な要素 $1_X$ があります。

::: theorem thm:yon-lemma (米田補題)
$\mathcal{C}$ を局所的な小さなカテゴリとし、$F$ を $\mathcal{C}$ のプレシーフとし、$X$ を $\mathcal{C}$ のオブジェクトとする。

1. 地図
$$ \theta \colon \operatorname{Nat}(\operatorname{Hom}(-, X), F) \to F(X) , \qquad \alpha \mapsto \alpha_X(1_X) , $$
は全単射です。その逆は、$f \colon Y \to X$ に対して、コンポーネント $\alpha^x_Y(f) = F(f)(x)$ を持つ $x \in F(X)$ を変換 $\alpha^x$ に送信します。
2. $\mathcal{C}$ を小さいものとします。そうすると、$X$ と $F$ では $\theta$ が自然になります。 $h \colon X' \to X$ およびプリシーブの射 $\beta \colon F \Rightarrow G$ の場合、
$$ \theta(\alpha \circ \operatorname{Hom}(-, h)) = F(h)(\theta(\alpha)) , \qquad \theta(\beta \circ \alpha) = \beta_X(\theta(\alpha)) . $$
:::

::: lean thm:yon-lemma
:::

ここで、$\operatorname{Hom}(-, h) \colon \operatorname{Hom}(-, X') \Rightarrow \operatorname{Hom}(-, X)$ は $g \mapsto h \circ g$ の変換です。 $h \circ (g \circ f) = (h \circ g) \circ f$なので当然です。

::: proof
証明には 5 つのステップがあります。

1. *$\alpha^x$は自然です。* $x \in F(X)$と$g \colon Y' \to Y$としましょう。 $f \colon Y \to X$の場合、
$$ F(g)(\alpha^x_Y(f)) = F(g)(F(f)(x)) = F(f \circ g)(x) = \alpha^x_{Y'}(f \circ g) , $$
$F$ はコンポジットを反転するためです。右側は$\alpha^x_{Y'}$を$\operatorname{Hom}(g, X)(f)$に適用したものなので、$g$の2乗が通います。
2. *$\theta(\alpha^x) = x$.* 定義によれば、$\theta(\alpha^x) = \alpha^x_X(1_X) = F(1_X)(x) = x$。
3. *すべての $\alpha$ は、$x = \theta(\alpha)$ の $\alpha^x$ です。* $\alpha$ を自然にし、$f \colon Y \to X$ とします。 $f$ の $\alpha$ の 2 乗は、すべての $h \in \operatorname{Hom}(X, X)$ について $\alpha_Y(h \circ f) = F(f)(\alpha_X(h))$ となります。 $h = 1_X$ を見てください。
$$ \alpha_Y(f) = F(f)(\alpha_X(1_X)) = F(f)(\theta(\alpha)) = \alpha^{\theta(\alpha)}_Y(f) . $$
4. *$\theta$ は全単射です。* ステップ 2 と 3 は、$x \mapsto \alpha^x$ が $\theta$ の右と左の逆であることを示しています。
5. *自然性。* $h \colon X' \to X$ の場合、変換 $\alpha \circ \operatorname{Hom}(-, h)$ は $1_{X'}$ を $\alpha_{X'}(h)$ に送信します。ステップ 3 では、これは $F(h)(\theta(\alpha))$ になります。 $\beta \colon F \Rightarrow G$ の場合、変換 $\beta \circ \alpha$ は $1_X$ を $\beta_X(\alpha_X(1_X)) = \beta_X(\theta(\alpha))$ に送信します。
:::

ステップ 3 が全体のアイデアであり、@fig:yon-lemma がそれを描きます。 $f$ の $\alpha$ の平方は、一方の側では要素 $1_X$ から $f$ に、もう一方の側では $\theta(\alpha)$ に要素を運びます。正方形は通勤するので、$\alpha_Y(f)$は$\theta(\alpha)$によって決定されます。 @thm:yon-cayley の証明における正しい乗算は、マップ $\operatorname{Hom}(f, X)$ の役割を果たします。

::: figure fig:yon-lemma {fig=f6-yon-lemma width=0.85}
証明の平方。左: $f \colon Y \to X$ の $\alpha \colon \operatorname{Hom}(-, X) \Rightarrow F$ の自然性スクエア。右: 要素上の同じ正方形。 ID $1_X$ は、上部に沿って $x = \alpha_X(1_X)$ に、左側に沿って $f$ に進みます。つまり、$\alpha_Y(f) = F(f)(x)$ になります。プログラムは、並列ペアのプレシーブとして $200$ ランダム グラフを取得し、$\operatorname{Hom}(-, 0)$ と $\operatorname{Hom}(-, 1)$ からのすべての自然変換をリストし、それぞれについてこの方程式をチェックします。
:::

パート 2 の 2 つの方程式は、2 つの正方形が可換であり、1 つは射 $h$ に対応し、もう 1 つはプレシーブの射に対応することを示しています。 @fig:yon-naturalityが描いてます。言葉で言えば、$\theta$ はオブジェクトとプレシーブの名前の付け方には依存しません。

::: figure fig:yon-naturality {fig=f6-yon-naturality width=0.9}
$\theta$の自然さ。左: $X$、$h \colon X' \to X$ 用。右: $F$、$\beta \colon F \Rightarrow G$ 用。各正方形の左側の垂直マップは、$\operatorname{Hom}(-, h)$ と $\beta$ で構成されます。プログラムは、並列ペアのプレシーブとしてランダム グラフの両方の正方形、$h = u$ と $h = v$、および検索で見つかったランダム グラフ間の $10$ 射 $\beta$ をチェックします。
:::

## 例

補題はカテゴリごとに異なる形式になります。

::: example ex:yon-lemma (4つのカテゴリの米田補題)
1. *グループ。* $\mathcal{C} = \mathsf{B}G$ とし、$F$ を、@ex:yon-presheaves のように、セット $Y$ に対する $G$ の正しいアクションとします。プレシーフ $\operatorname{Hom}(-, \ast)$ は右乗算を使用した $G$ であり、自然な変換は $\sigma(h g) = \sigma(h) \cdot g$ を使用したマップ $\sigma \colon G \to Y$ です。補題では、$\sigma$ は $\sigma(1)$、$\sigma(g) = \sigma(1) \cdot g$ によって決定され、各 $y \in Y$ は 1 つを与えると述べています。 $Y = G$ の場合、これは @thm:yon-cayley です。
2. *ポーズ。* $P$ をポーズセット、$D$ をダウンセットとします。 $y \in D$ の場合は $F(y)$ に 1 つの要素があり、それ以外の場合は要素がありません。 $D$はダウンセットなのでプレシーフになります。自然な変換 $\operatorname{Hom}(-, x) \Rightarrow F$ は、1 つの要素を持つセットから各 $y \le x$ の $F(y)$ へのマップです。 $\mathord{\downarrow} x \subseteq D$ の場合は 1 つありますが、それ以外の場合はありません。補題は、まさに $x \in D$ のときに 1 つが存在することを示しています。
3. *グラフ。* 並列ペアでは、$\operatorname{Hom}(-, 0)$ は 1 つの頂点を持ちエッジのないグラフであり、$\operatorname{Hom}(-, 1)$ は 2 つの異なる頂点の間に 1 つのエッジがあるグラフです。最初のグラフからグラフ $F$ への射は、$F$ の頂点を選択します。 2 番目の射は、エッジとその端を選択します。補題も同じことを示しています。$F(0)$ は頂点のセットであり、$F(1)$ はエッジのセットです。
4. *セットします* $\mathcal{C} = \mathsf{Set}$ と $F = \mathcal{P}$ とします。自然変換 $\operatorname{Hom}(-, X) \Rightarrow \mathcal{P}$ は、サブセット $S \subseteq X$ と一致します。 $S$ 用のものは、$f \colon Y \to X$ を $f^{-1}(S)$ に送信します。
:::

$F = \operatorname{Hom}(-, Y)$ のケースは、区別するのに十分重要です。次節のベースとなります。

::: corollary cor:yon-hom (ホム関手間の変換)
$\mathcal{C}$ を局所的に小さいカテゴリとします。それぞれの自然変換 $\alpha \colon \operatorname{Hom}(-, X) \Rightarrow \operatorname{Hom}(-, Y)$ は $\operatorname{Hom}(-, h)$ であり、正確に 1 つの射 $h \colon X \to Y$、つまり $h = \alpha_X(1_X)$ に対する $h$ との合成です。
:::

::: proof
@thm:yon-lemma、$\alpha = \alpha^h$ によって、正確に 1 つの $h \in \operatorname{Hom}(X, Y)$、つまり $h = \alpha_X(1_X)$ になります。 $f \colon Z \to X$、$\alpha^h_Z(f) = \operatorname{Hom}(f, Y)(h) = h \circ f$用。つまり$\alpha^h = \operatorname{Hom}(-, h)$。
:::

::: lean cor:yon-hom
:::

## 共変形式

$\mathcal{C}$ に関するすべてのステートメントには、$\mathcal{C}^{\mathrm{op}}$ (@thm:cat-duality) に関する二重ステートメントがあります。関手 $G \colon \mathcal{C} \to \mathsf{Set}$ は、$\mathcal{C}^{\mathrm{op}}$ および $\operatorname{Hom}_{\mathcal{C}^{\mathrm{op}}}(-, A) = \operatorname{Hom}_{\mathcal{C}}(A, -)$ のプリシーフです。したがって、補題には 2 番目の形式があります。

::: corollary cor:yon-covariant (共変米田補題)
$\mathcal{C}$ を局所的な小さなカテゴリ、$G \colon \mathcal{C} \to \mathsf{Set}$ を関手、$A$ をオブジェクトとしましょう。マップ $\alpha \mapsto \alpha_A(1_A)$ は、$\operatorname{Nat}(\operatorname{Hom}(A, -), G)$ から $G(A)$ への全単射です。その逆は、$f \colon A \to Y$ の場合、$a \in G(A)$ をコンポーネント $f \mapsto G(f)(a)$ を持つ変換に送信します。
:::

::: proof
@thm:yon-lemma を $\mathcal{C}^{\mathrm{op}}$ 上のプレシーフ $G$ とオブジェクト $A$ に適用します。 $\mathcal{C}$ の射 $f \colon A \to Y$ は、$\mathcal{C}^{\mathrm{op}}$ の射 $Y \to A$ であり、$G$ は $G(f)$ に送信されます。
:::

::: lean cor:yon-covariant
:::

共変形式は、操作に関する質問に答えます。 $U \colon \mathsf{Grp} \to \mathsf{Set}$ を忘却関手とします。自然変換 $\tau \colon U \Rightarrow U$ は、各グループのマップ $\tau_G \colon G \to G$ で、各準同型写像 $\psi$ は $\psi(\tau_G(g)) = \tau_{G'}(\psi(g))$ です。マップ $g \mapsto g^n$ はそのような操作です。他にもいますか？ @ex:yon-representable、$U \cong \operatorname{Hom}(\mathbb{Z}, -)$ による。したがって、演算は @cor:yon-covariant による $U(\mathbb{Z}) = \mathbb{Z}$ の要素と一致し、$n$ の演算は $g \mapsto g^n$ になります。すべての準同型と可換なすべての群に対する 1 つの変数のすべての演算は累乗です。

::: check chk:yon-lemma
1. $\mathsf{Set}$ および $X = \{1, 2, 3\}$ のプレシーフ $\mathcal{P}$ の場合、マップ $f \colon \{a, b\} \to X$、$f(a) = 1$、$f(b) = 3$ で $S = \{1, 2\}$ の変換 $\alpha^S$ を書き込みます。
2. $F$ を 1 つの頂点と 2 つのループを持つグラフとする。 $\operatorname{Hom}(-, 1)$ から $F$ までのグラフの射はいくつありますか?
3. @cor:yon-covariant によって、忘却関手 $\mathsf{CRing} \to \mathsf{Set}$ からそれ自体への自然な変換はいくつありますか?それらについて説明してください。
:::
