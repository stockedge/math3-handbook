---
title: スカラー
---

@sec:mnct-opening の各例で単位の準同型が交換されるのはなぜですか? $\operatorname{End}(I)$ のセットには 2 つの製品があります。 1 つは複合 $s \circ t$ で、もう 1 つは $s \otimes t$ からのものです。交換法 @eq:mnct-interchange がそれらを結び付けるだけで十分です。

## 2製品を1セットに

::: theorem thm:mnct-eckmann-hilton (エックマン・ヒルトンの議論)
$S$ は $\cdot$ と $\star$ の 2 つの製品とのセットとします。 $e$ を $\cdot$ の両面ユニット、$e'$ を $\star$ の両面ユニットとする。次のように仮定します。
$$ (a \star b) \cdot (c \star d) = (a \cdot c) \star (b \cdot d) $$ {#eq:mnct-two-products}
すべての$a, b, c, d \in S$に。次に、$e = e'$、2 つの積は等しく、この積は可換性および結合性があります。
:::

::: proof
まず単位を比較します。
$$ e = e \cdot e = (e \star e') \cdot (e' \star e) = (e \cdot e') \star (e' \cdot e) = e' \star e' = e' . $$
以降、$e$ が両製品の単位となります。 $a, b \in S$の場合、
$$ a \cdot b = (a \star e) \cdot (e \star b) = (a \cdot e) \star (e \cdot b) = a \star b , $$
$$ a \cdot b = (e \star a) \cdot (b \star e) = (e \cdot b) \star (a \cdot e) = b \star a . $$
したがって、すべての $a$ および $b$ に対して $a \cdot b = a \star b = b \star a$ となり、積は可換です。結合則については、両方の役割を持つ 1 つの製品で @eq:mnct-two-products を使用します。
$$ (a \cdot b) \cdot c = (a \cdot b) \cdot (e \cdot c) = (a \cdot e) \cdot (b \cdot c) = a \cdot (b \cdot c) . $$
:::

これは **エックマン-ヒルトン議論** です。 @fig:mnct-eckmann-hilton はそれを動きとして表示します。結合法則を仮定していないことに注意してください。

::: figure fig:mnct-eckmann-hilton {fig=f14-mnct-eckmann-hilton width=0.95}
エックマン・ヒルトンの議論。横に並んだボックスは $\cdot$ で乗算され、上下にあるボックスは $\star$ で乗算されます。交換法則により、最初に列を乗算するか行を乗算するかに関係なく、4 つのボックスの正方形は 1 つの値を持ちます。 $e$ のボックスは空きスペースです。したがって、$a$ は $b$ の上の場所から $b$ の下の場所に移動でき、5 つの正方形は同じ値になります。
:::

## 単位の準同型

::: corollary cor:mnct-scalars (スカラーは可換モノイドを形成します)
$\mathcal{C}$ をモノイダル圏とする。 $s, t \in \operatorname{End}(I)$の場合、
$$ s \circ t = t \circ s = \lambda_I \circ (s \otimes t) \circ \lambda_I^{-1} . $$
したがって、$\operatorname{End}(I)$ は積として合成を伴う可換モノイドです。
:::

::: proof
$s \cdot t = s \circ t$ と $s \star t = \lambda_I \circ (s \otimes t) \circ \lambda_I^{-1}$ とします。 $\cdot$の単位は$1_I$です。これは $\star$ の単位でもあります。$\lambda$ の自然性により $1_I \star t = t$ が得られます。 $\rho$ の自然性により $\rho_I \circ (s \otimes 1_I) \circ \rho_I^{-1} = s$ が得られ、これは $\rho_I = \lambda_I$ by @thm:mnct-kelly なので $s \star 1_I$ になります。 $\otimes$ の交換則は次のようになります。
$$ (a \star b) \circ (c \star d) = \lambda_I \circ ((a \circ c) \otimes (b \circ d)) \circ \lambda_I^{-1} = (a \circ c) \star (b \circ d) . $$
したがって、@thm:mnct-eckmann-hilton が適用されます。
:::

@sec:mnct-opening の 3 つのステートメントは、集合、ベクトル空間、および関手の場合の必然的な結果です。 $\operatorname{End}(I)$ の要素は **モノイダル圏のスカラー**です。 $K$ 空間、表現、行列の場合、スカラーは $K$ の要素です。 $\mathsf{Rel}$ には、空の関係と恒等の 2 つのスカラーがあり、その積は単語「and」です。

## 2つのアクション

モノイダル圏では、射にスカラーを乗算する方法が 2 つあります。 $s \in \operatorname{End}(I)$ と $f \colon A \to B$ の場合は次のようにします
$$ s \cdot f = \lambda_B \circ (s \otimes f) \circ \lambda_A^{-1} , \qquad f \cdot s = \rho_B \circ (f \otimes s) \circ \rho_A^{-1} . $$ {#eq:mnct-アクション}
どちらも射 $A \to B$ です。交換法と $\lambda$ の自然性により、最初のものは次のとおりです。
$$ s \cdot f = (s \cdot 1_B) \circ f = f \circ (s \cdot 1_A) . $$ {#eq:mnct-left-action}
つまり、$1_I \cdot f = f$、および$(s \circ t) \cdot f = (s \cdot 1_B) \circ (t \cdot 1_B) \circ f = s \cdot (t \cdot f)$です。モノイド $\operatorname{End}(I)$ は、左から $\operatorname{Hom}(A, B)$ に作用し、右からも同様に作用します。線形マップの場合、2 つのアクションは一致します。一般的にもそうなのでしょうか？

::: proposition prop:mnct-two-actions (2つのアクションは異なります)
オブジェクト $A$ とスカラー $s$ ($s \cdot 1_A \neq 1_A \cdot s$ など) を持つモノイド カテゴリがあります。 $(\mathbb{C}, \mathbb{C})$-bimodules のカテゴリでは、$A = \overline{\mathbb{C}}$ をアクションを持つグループ $\mathbb{C}$ にします。
$$ c \cdot z = cz , \qquad z \cdot c = z \bar{c} \qquad (c \in \mathbb{C}, \ z \in \overline{\mathbb{C}}) . $$
$s$ を $I = \mathbb{C}$ 上のスカラー $z \mapsto iz$ とします。次に、$s \cdot 1_A$ は $i$ と乗算し、$1_A \cdot s$ は $-i$ と乗算します。
:::

::: proof
$\overline{\mathbb{C}}$ 上の 2 つのアクションは相互接続するため、バイモジュールです。マップ $s$ は、$i(czd) = c(iz)d$ 以降の双モジュールの射です。次に、要素 $z \in \overline{\mathbb{C}}$ をたどります。左側には、
$$ z \mapsto 1 \otimes z \mapsto i \otimes z \mapsto iz , $$
$\lambda^{-1}$、$s \otimes 1$、$\lambda$ による。右側には、
$$ z \mapsto z \otimes 1 \mapsto z \otimes i \mapsto z \cdot i = z \bar{\imath} = -iz . $$
これらは $z = 1$ では異なります。
:::

したがって、スカラーは常にオブジェクトの一方の側からもう一方の側に渡されるわけではありません。 $K$ (@def:mnct-linear) 上の線形モノイド カテゴリでは、これはスカラー $c 1_I$ と $c \in K$ では起こりません。$\otimes$ は双線形であるため、両方のアクションは $f$ を $cf$ に送信します。 @prop:mnct-two-actionsと矛盾はありません。すべての $(\mathbb{C}, \mathbb{C})$ バイモジュールのカテゴリは、$\mathbb{Q}$ に対する線形モノイド カテゴリであり、スカラー $s$ は、$c \in \mathbb{Q}$ を伴う $c 1_I$ の形式ではありません。

## リングの中心

モジュールの関手の場合、スカラーは既知のオブジェクトです。

::: proposition prop:mnct-center (モジュール上のファンクターのスカラー)
$R$ をリング、$\mathsf{Mod}_R$ を左側の $R$ モジュールのカテゴリとします。関手 $\mathsf{Mod}_R \to \mathsf{Mod}_R$ のモノイダル圏では、モノイド $\operatorname{End}(I)$ は $R$ の中心と同型です。中心要素 $c$ は、コンポーネント $M \to M$、$m \mapsto cm$ による自然な変換に対応します。
:::

::: proof
$c$ を中心 (@def:rng-center) とします。マップ $m \mapsto cm$ は、$c(rm) = r(cm)$ 以降、$R$ 線形であり、各 $R$ 線形マップ $M \to N$ と交換されます。つまり、$\theta^c \colon 1 \Rightarrow 1$、$\theta^c \circ \theta^d = \theta^{cd}$という自然な変換になります。

逆に、$\theta \colon 1 \Rightarrow 1$ を自然とし、$c = \theta_R(1) \in R$ とします。モジュール $M$ および $m \in M$ の場合、マップ $f \colon R \to M$、$r \mapsto rm$ は $R$ 線形であるため、
$$ \theta_M(m) = \theta_M(f(1)) = f(\theta_R(1)) = cm . $$
$M = R$ の場合、$\theta_R(r) = cr$ になります。ただし、$\theta_R$ は $R$ 線形であるため、$\theta_R(r) = r \theta_R(1) = rc$ になります。したがって、$c$ が中心であり、$\theta = \theta^c$ です。中心要素が異なると、$1 \in R$ で異なる値が得られます。
:::

したがって、$R$ を使用せずに、モジュールのカテゴリから $R$ の中心を読み取ることができます。同値 $\mathsf{Mod}_R \simeq \mathsf{Mod}_{R'}$ は、1 つの恒等関手の自然準同型を他の恒等関手の自然準同型へと伝えます。 A6 では、$R$ と $R'$ の中心がリング (@thm:mrt-center) として同型であることが証明されます。

::: check chk:mnct-scalars
1. @cor:mnct-scalars の証明ではケリーの定理がどこで使用されますか?
2. $\{0, 1\}$ で、どちらも $1$ という単位を持つ 2 つの異なる製品を見つけます。 @eq:mnct-two-products が失敗する要素を見つけます。
3. $R$ が $K$ 上の $2 \times 2$ 行列の環である場合、関手 $\mathsf{Mod}_R \to \mathsf{Mod}_R$ の $\operatorname{End}(I)$ を求めます。
:::
