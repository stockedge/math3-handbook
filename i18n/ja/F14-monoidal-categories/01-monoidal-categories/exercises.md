---
title: 演習
---

::: exercise exr:mnct-pentagon-sets {level=1}
$X$、$Y$、$Z$、$T$をセットとする。五角形の両方のルートに沿って要素 $(((x, y), z), t)$ をたどって、集合の積を求めます。次に、三角形の両側に沿って $((x, \ast), y)$ に従います。
:::

::: exercise exr:mnct-rho-unit {level=1}
モノイド範疇の各オブジェクト $A$ の $\rho_{A \otimes I} = \rho_A \otimes 1_I$ と $\lambda_{I \otimes A} = 1_I \otimes \lambda_A$ を示します。どの公理が必要ですか?
:::

::: exercise exr:mnct-end-unit {level=1}
積 $X \times Y$ を含むセット、素和集合を含むセット、$K$ 空間、および $G$ 段階的空間については、$\operatorname{End}(I)$ を検索します。 $K$ に $q$ 要素がある場合、それぞれの場合に要素はいくつありますか?
:::

::: exercise exr:mnct-power-set {level=1}
$P(X)$ を $X$ のサブセットのセットとし、$\varphi(S, T) = S \times T$ と $\varphi_0(\ast) = \{\ast\}$ を @ex:mnct-functors のようにします。

1. 要素の @eq:mnct-lax-assoc および @eq:mnct-lax-unit を確認します。
2. $\varphi$ と $\varphi_0$ を選択しないと、$P$ が強力なモノイド関手になることを示します。
3. $M \subseteq X \times Y$ の場合は、$\psi(M) = (p(M), q(M))$ とします。ここで、$p$ と $q$ は、$X$ と $Y$ への投影です。 $\psi(\varphi(S, T))$を計算します。空のセットに注意してください。
:::

::: exercise exr:mnct-topological-group {level=2}
G1の読者向け。 $G$ を中立要素 $e$ を持つトポロジカル グループとする。基本グループ $\pi_1(G, e)$ には積 $[f] \cdot [g] = [f * g]$ があり、最初にループ $f$、次にループ $g$ があります。 $[f] \star [g]$ をループ $t \mapsto f(t) g(t)$ のクラスとします。

1. 積 $\star$ が明確に定義されていること、および両方の積がユニットとして定数ループのクラスを持っていることを示します。
2. @thm:mnct-eckmann-hilton から、$\pi_1(G, e)$ が可換であり、$f * g$ が $t \mapsto f(t) g(t)$ とホモトピックであることを推定します。
3. $G$ の製品にグループのどのプロパティを使用しましたか?
:::

::: exercise exr:mnct-invariants {level=2}
$G$ の表現 $V$ の場合、$V^G$ を、すべての $g \in G$ に対する $gv = v$ を含むベクトル $v$ の空間とします。 $V \mapsto V^G$ が $\operatorname{Rep}_K(G)$ から $\mathsf{Vect}_K$ までの緩いモノイド関手であり、各マップ $\varphi_{V, W} \colon V^G \otimes W^G \to (V \otimes W)^G$ が単射であることを示します。 $V$ と $W$ の次元が $1$ で、準同型が $\chi, \psi \colon G \to K^\times$ であるとします。 $\varphi_{V, W}$ が同型写像となるのはいつですか?
:::

::: exercise exr:mnct-graded-characters {level=2}
モノイド構造として恒等マップを持つ $\mathsf{Vect}_K(G)$ の恒等関手を取ります。それ自体に対するモノイド自然変換が準同型写像 $\chi \colon G \to K^\times$ に対応することを示します。 $G = \mathbb{Z}/2$ はいくつありますか?
:::

::: exercise exr:mnct-one-object {level=2}
モノイド $M$ は、1 つのオブジェクト $\ast$、射としての $M$ の要素、および合成としての $M$ の積を持つカテゴリを与えます。

1. $M$ が可換である場合に、この圏がモノイド構造を持つことを示します。
2. $M$ を可換とし、$\otimes$ を射に関する $M$ の積とします。 $\alpha = 1$ と $\lambda = \rho$、および $M$ の各反転要素がこの $\lambda$ になり得ることを示します。
:::

::: exercise exr:mnct-equivalence-compose {level=2}
2 つのモノイド等価の合成がモノイド等価であることを示します。 「モノイド的に等価」とはモノイド範疇上の同値関係であると推測します。
:::

::: exercise exr:mnct-identity-endomorphisms {level=3}
1. $R = \mathbb{Z}$、環 $M_n(K)$、および群代数 $K[S_3]$ について、$\mathsf{Mod}_R$ の単位関手のそれ自体への自然変換を求めます。
2. 有限アーベル群のカテゴリについて、$n$ の約数 $m$ ごとに、$c_n$ が $\mathbb{Z}/n \to \mathbb{Z}/m$ によって $c_m$ に送信されるように、それらが $c_n \in \mathbb{Z}/n$ を持つファミリー $(c_n)_{n \ge 1}$ に対応することを示します。整数の乗算ではないものを見つけます。
:::

::: exercise exr:mnct-normalize {level=3}
$\omega \colon G^3 \to K^\times$ を 3-cocycle とします。

1. 各共境界が 3 共環であることを示します。
2. $\omega(1, 1, 1) = 1$ を表示します。
3. $\omega \cdot \partial \beta$ が正規化されるようなマップ $\beta \colon G^2 \to K^\times$ を検索します。ヒント: $\omega(a, 1, b) = \omega(a, 1, 1) \, \omega(1, 1, b)$。
:::

::: exercise exr:mnct-z3 {level=3}
$n \ge 2$ にしましょう。 $0 \le b, c < n$ の場合、$b + c \ge n$ の場合は $\kappa(b, c) = 1$、そうでない場合は $0$ にします。これは、$b$ と $c$ をモジュロ $n$ で加算したときのキャリーです。 $\zeta \in K$ と $\zeta^n = 1$ の場合
$$ \omega_\zeta(a, b, c) = \zeta^{a \kappa(b, c)} \qquad (0 \le a, b, c < n) . $$ {#eq:mnct-cyclic}

1. $\omega_\zeta$ が $\mathbb{Z}/n$ の正規化された 3 共サイクルであることを示します。ヒント: $\kappa(b, c) = (b + c - [b + c])/n$、$[x]$ は $x$ の $n$ モジュロの余りです。
2. 3 コサイクル $\omega$ の場合は、$\mathbb{Z}/n$ を $N(\omega) = \prod_{j = 0}^{n - 1} \omega(1, j, 1)$ にします。各 $\beta$ の $N(\partial \beta) = 1$ と $N(\omega_\zeta) = \zeta$ を表示します。
3. $n = 3$、$K = \mathbb{C}$、$\zeta, \xi \in \{1, e^{2 \pi i/3}, e^{4 \pi i/3}\}$とします。恒等関手は $\zeta = \xi$ に対してのみ強いモノイド関手 $\mathsf{Vect}_{\mathbb{C}}(\mathbb{Z}/3, \omega_\zeta) \to \mathsf{Vect}_{\mathbb{C}}(\mathbb{Z}/3, \omega_\xi)$ に拡張されることを示します。
:::

::: exercise exr:mnct-cyclic-classes {level=4 source=etingof2015}
2 つの 3-cocycle は、その商が共有境界である場合、同じクラスに属します。 $n \ge 2$ の場合、循環グループ $\mathbb{Z}/n$ には、値が $\mathbb{C}^\times$ の 3 共サイクルの $n$ クラスが正確に含まれていることを示します。ヒント: コサイクル $\omega$ の場合、$F(a) = \prod_{j} \omega(a, j, 1)$ とし、$(a, b, j, 1)$ に対する方程式 @eq:mnct-cocycle をすべての $j$ に乗算します。
:::

::: exercise exr:mnct-compute-z4 {level=2 compute=true}
$G = \mathbb{Z}/4$ には `cocycle` パッケージを使用します。関数 `Carry(4, k)` は $\zeta = i^k$ の共サイクル @eq:mnct-cyclic であり、`Invariant` は $N(\omega)$ の指数を計算します。

1. 五角形の $k = 0, 1, 2, 3$ を確認し、`Invariant` を計算します。各チェックには $256$ の方程式があります。
2. $(1, 1, 1)$ の `Carry(4, 1)` の値を $i$ 倍に変更します。現在、$256$ 方程式のうち何個が失敗していますか?
:::

::: exercise exr:mnct-lean-units {level=2 lean=true}
Mathlib では、`λ_ X` と `ρ_ X` はオブジェクト `X` の単位マップ、`𝟙_ C` は単位オブジェクト、`f ▷ X` と `X ◁ f` は $f \otimes 1_X$ と $1_X \otimes f$ です。補題 `unitors_equal` を使用せずに、Leanで @eq:mnct-kelly-unit を証明します。

```lean
import Mathlib.CategoryTheory.Monoidal.Category
open CategoryTheory MonoidalCategory

example {C : Type*} [Category C] [MonoidalCategory C] :
    (λ_ (𝟙_ C)).hom = (ρ_ (𝟙_ C)).hom := by
  sorry
```
:::

## それについて話してください

- *教えてください* なぜ五角形には 3 つの要素ではなく 4 つの要素が必要なのかを友達に説明してください。ベクトル空間でマップ $-\alpha$ を使用し、友達に標識を数えてもらいましょう。
- 本にはセットについては「通常の識別まで」$(A \times B) \times C = A \times (B \times C)$と書いてあります。すべての同型写像を等式として読んだ場合、この章のどのステートメントが失われますか?
- プロジェクト: 次数 $4$ または $6$ のグループを選択し、その正規化された 3 共サイクルを値 $\pm 1$ でリストするプログラムを作成します。境界によってどれが異なっているかを調べてください。
