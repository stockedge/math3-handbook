---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:mnct-opening
1. $((ab)c)d$、$(a(bc))d$、$(ab)(cd)$、$a((bc)d)$、$a(b(cd))$の5製品です。ワンステップで $(a(bc))d$ と $(ab)(cd)$ に到達します。
2. $p_6 = 1 \cdot 14 + 1 \cdot 5 + 2 \cdot 2 + 5 \cdot 1 + 14 \cdot 1 = 42$。
3. 短いルートには係数 $c^2$ があり、長いルートには $c^3$ があります。彼らは $c = 0$ と $c = 1$ について同意します。 $c = 0$ の場合、マップ $c \alpha$ は同型ではないため、$\alpha$ 自体のみが残ります。
:::

::: answer chk:mnct-examples
1. $I \times I$ には、空のリレーション $\varnothing$ とアイデンティティ $\{(\ast, \ast)\}$ の 2 つのサブセットがあります。コンポジットは、両方のリレーションが一致する場合にのみアイデンティティとなり、それ以外の場合は $\varnothing$ になります。
2. $0$ 度の部分は $V_0 \otimes V_0 \oplus V_1 \otimes V_1$ で、寸法は $4 + 1 = 5$ です。度数 $1$ の部分は、寸法 $2 + 2 = 4$ の $V_0 \otimes V_1 \oplus V_1 \otimes V_0$ です。
3. $g(v \otimes w) = \chi(g) v \otimes \psi(g) w$以降の準同型$g \mapsto \chi(g) \psi(g)$。
:::

::: answer chk:mnct-unit
1. 両側の右側の$\alpha_{X, I \otimes A, B} \circ (\alpha_{X, I, A} \otimes 1_B)$をキャンセルすると。
2. 唯一のマップ、$\ast \mapsto 0$。
3. 三角形の両側は $(v \otimes c) \otimes w$ を $2c \, v \otimes w$ に送信します。条件 $\lambda'(u(c) \otimes v) = cv$ は $2 u(c) = c$ と言っているので、$u(c) = c/2$ になります。
:::

::: answer chk:mnct-scalars
1. 正しい単位法則 $s \star 1_I = s$ の場合。 $\rho$ の自然性は $\rho_I$ でこの法則を与え、積 $\star$ は $\lambda_I$ で定義されます。
2. $a \cdot b = ab$ とし、$a = b$ の場合は $a \star b = 1$、それ以外の場合は $0$ とします。どちらも $1$ というユニットを持っています。 $(0 \star 0) \cdot (0 \star 1) = 1 \cdot 0 = 0$はありますが、$(0 \cdot 0) \star (0 \cdot 1) = 0 \star 0 = 1$です。
3. 行列リングの中心はスカラー行列のセットであるため、$\operatorname{End}(I) \cong K$ x @prop:mnct-center になります。
:::

::: answer chk:mnct-functors
1. $m, n \ge 1$の$4mn \neq 2mn$なので強くはありません。 $\varphi((v, v') \otimes (w, w')) = (v \otimes w, v' \otimes w')$と$\varphi_0(c) = (c, c)$では緩いです。 2 つのコンポーネントのそれぞれにおいて、@eq:mnct-lax-assoc と @eq:mnct-lax-unit は恒等関数の方程式です。
2. 射 $K \to V$ は次数を保持し、$K$ は次数 $1$ を持ちます。したがって、点は $V_1$ のベクトルであり、$1$ は $G$ の中立要素です。
3. $K^{(X)}$ の要素 $u = \sum_x u_x e_x$ と $K^{(Y)}$ の $v = \sum_y v_y e_y$ のペアは、$u \otimes v$ に進み、次に $\sum_{x, y} u_x v_y \, e_{(x, y)}$ に進みます。
:::

::: answer chk:mnct-equivalence
1. いいえ、自由ベクトル空間関手は強力ですが、その右随伴である集合への忘却関手は緩いだけです。 $(0, 0)$ と $(0, 1)$ は同じイメージを持っているため、マップ $U(V) \times U(W) \to U(V \otimes W)$ は $V = W = K$ の全単射ではありません。
2. @thm:adj-adjoint-equivalence により、$G$ が随伴準逆行列となるように $\eta$ と $\varepsilon$ を選択できます。 @thm:mnct-equivalence により、それは強力なモノイド構造を持ち、準逆関数として圏の等価性を示します。
3. ここでは $(f \boxtimes 1)(2i + k) = 2 f(i) + k$ なので、$0, 1, 2, 3$ は $2, 3, 0, 1$ になります。
:::

::: answer chk:mnct-cocycle
1. 方程式は $\omega(1, 1, 1) \, \omega(0, 0, 1) \, \omega(0, 1, 1) = \omega(0, 1, 0) \, \omega(1, 1, 1)$、つまり $(-1) \cdot 1 \cdot 1 = 1 \cdot (-1)$ です。
2. 次に、$-1 = 1$ となるため、$\omega$ は定数 $1$ になります。 $\beta = 1$の$\partial \beta$です。
3. 方程式は $(-1)^3 = (-1)^2$ となります。したがって、$K$ が $2$ の特性を持っている場合にのみ、コサイクルとなります。これは@sec:mnct-openingのマップ$-\alpha$です。
:::

## 演習

::: solution exr:mnct-pentagon-sets
短いルートは $(((x, y), z), t) \mapsto ((x, y), (z, t)) \mapsto (x, (y, (z, t)))$ です。長いルートは$(((x, y), z), t) \mapsto ((x, (y, z)), t) \mapsto (x, ((y, z), t)) \mapsto (x, (y, (z, t)))$です。三角形の場合、$\alpha$、次に $1 \times \lambda$ を実行すると $((x, \ast), y) \mapsto (x, (\ast, y)) \mapsto (x, y)$ が得られ、$\rho \times 1$ は一度に $(x, y)$ を与えます。
:::

::: solution exr:mnct-rho-unit
射 $\rho_A \colon A \otimes I \to A$ に対する $\rho$ の自然性は $\rho_A \circ \rho_{A \otimes I} = \rho_A \circ (\rho_A \otimes 1_I)$ となります。 $\rho_A$ は同型なのでキャンセルできます。 2 番目の式は $\lambda_A$ と同じです。 $\rho$ と $\lambda$ が自然同型であり、五角形も三角形も必要ないことだけが必要です。
:::

::: solution exr:mnct-end-unit
集合の積の場合は 1 つのマップ $\{\ast\} \to \{\ast\}$ があり、素結合の場合は 1 つのマップ $\varnothing \to \varnothing$ があります。 $K$ 空間の場合、各線形マップ $K \to K$ は $K$ の要素で乗算されます。傾斜空間の場合、単位は $1$ の $K$ であり、これらのマップはすべてその次数を保持します。したがって、番号は $1$、$1$、$q$、$q$ となります。
:::

::: solution exr:mnct-power-set
1. $\alpha$配下の$(S \times T) \times U$のイメージがこのセットなので、@eq:mnct-lax-assocの両側は$((S, T), U)$を$S \times (T \times U)$に送信します。ユニットの場合は $(\ast, S) \mapsto \{\ast\} \times S$、$\lambda$ の下のイメージは $S$ です。 $\rho$ の方程式も同様です。
2. 強い関手では、$\varphi_0$ は $\{\ast\}$ から $P(\{\ast\})$ への全単射です。ただし、このセットには $\varnothing$ と $\{\ast\}$ の 2 つの要素があります。
3. $S$ と $T$ が空でない場合、$S \times T$ の投影は $S$ と $T$ となるため、結果は $(S, T)$ になります。そのうちの 1 つが空の場合は、$S \times T = \varnothing$ となり、結果は $(\varnothing, \varnothing)$ になります。
:::

::: solution exr:mnct-topological-group
1. $H$ を、$f$ から $f'$ へのループと、$g$ から $g'$ への $H'$ のループのホモトピーとする。 $G$の積は連続、$ee = e$となります。したがって、$(t, s) \mapsto H(t, s) H'(t, s)$ は、$t \mapsto f(t) g(t)$ から $t \mapsto f'(t) g'(t)$ までのループのホモトピーです。定数ループ $c_e$ は $f(t) e = f(t) = e f(t)$ を満たすため、$[c_e]$ は $\star$ のユニットになります。ループの積の場合、それはグループ $\pi_1(G, e)$ のユニットです。
2. ループ $t \mapsto f(t) g(t)$ と $t \mapsto f'(t) g'(t)$ は、次々にループされます。
$$ t \mapsto \begin{cases} f(2t) \, g(2t) & \text{if } t \le 1/2 , \\ f'(2t - 1) \, g'(2t - 1) & \text{if } t \ge 1/2 . \end{cases} $$
これは、$f * f'$ と $g * g'$ の点ごとの積でもあります。したがって、@eq:mnct-two-products が成り立ち、定理は 2 つの積が等しく可換であることを示しています。
3. 製品が連続していることと、$e$ が両面ユニットであることのみです。結合法則とその逆は必要ありません。
:::

::: solution exr:mnct-invariants
射 $f \colon V \to W$ は、$g f(v) = f(gv) = f(v)$ から $V^G$ を $W^G$ に送信します。したがって、関手があります。 $v \in V^G$ と $w \in W^G$ には $g(v \otimes w) = v \otimes w$ があるため、包含 $V^G \otimes W^G \to V \otimes W$ のイメージは $(V \otimes W)^G$ にあります。 $\varphi_{V, W}$です。 $V^G$ の基底と $W^G$ の基底は $V$ と $W$ の基底に拡張されるため、単射的です。マップ $\varphi_0 \colon K \to K^G = K$ がアイデンティティです。すべてのマップはベクトル空間のマップの制限であるため、@eq:mnct-lax-assoc と @eq:mnct-lax-unit が成り立ちます。

寸法 $1$ の場合、スペース $V^G$ は、$\chi = 1$ の場合は $V$、それ以外の場合は $0$ になります。したがって、$\chi = \psi = 1$ の場合、$V^G \otimes W^G$ の寸法は正確に $1$ となり、$\chi \psi = 1$ の場合、$(V \otimes W)^G$ の寸法は正確に $1$ になります。マップ $\varphi_{V, W}$ は、$\chi \psi = 1$ と $\chi \neq 1$ の場合を除いて同型です。
:::

::: solution exr:mnct-graded-characters
$\theta$ を恒等関手の自然変換とする。 $K_a$ では、スカラー $\chi(a) \in K$ です。ベクトル $v \in V_a$ の場合、射 $K_a \to V$、$1 \mapsto v$ を取ります。当然のことながら$\theta_V(v) = \chi(a) v$。逆に、各マップ $\chi \colon G \to K$ に対して、この式は自然な変換を定義します。 @eq:mnct-transformation の最初の方程式は $\theta_{V \otimes W} = \theta_V \otimes \theta_W$ となります。 $K_a \otimes K_b$ ではこれは $\chi(ab) = \chi(a) \chi(b)$ であり、すべての $V$ および $W$ にはこれで十分です。 2 番目の方程式は $\chi(1) = 1$ となります。したがって、$\chi(a) \chi(a^{-1}) = 1$、および $\chi$ は $K^\times$ の準同型です。

$\mathbb{Z}/2$ の場合は $\chi(1)^2 = 1$ が必要なので、$\chi(1) = \pm 1$ になります。これらは 2 つの変換であり、$K$ に特性 $2$ がある場合の 1 つです。
:::

::: solution exr:mnct-one-object
1. モノイド構造がある場合、単位オブジェクトは $\ast$ であり、$\operatorname{End}(\ast) = M$ は @cor:mnct-scalars によって可換です。逆に、$M$ を可換とし、$m \otimes n = mn$ とします。交換法には $(m' m)(n' n) = (m' n')(m n)$ と記載されており、これが成り立ちます。 $\alpha = \lambda = \rho = 1$ ではすべての公理が成り立ちます。
2. $a$ を要素 $\alpha$ とします。次に、$1 \otimes a = a = a \otimes 1$、つまり五角形は $a^3 = a^2$ となります。 $a$は反転可能なので、$a = 1$。三角形には$\lambda = \rho$と書かれています。可逆要素 $u$ の場合、$M$ は可換であり、三角形が成り立つため、マップ $\lambda = \rho = u$ は自然です。
:::

::: solution exr:mnct-equivalence-compose
$F$ と $F'$ を、準逆関数 $G$ と $G'$ を持つモノイド同値とする。 @prop:mnct-compose により、$F' \circ F$ は強いモノイドです。 $G G' F' F \cong G F \cong 1$ および $F' F G G' \cong F' G' \cong 1$ 以来、これは準逆 $G \circ G'$ と同等です。恒等関手はモノイド同値であるため、関係は帰納的です。 @thm:mnct-equivalence によって対称的であり、最初の部分によって推移的になります。
:::

::: solution exr:mnct-identity-endomorphisms
1. @prop:mnct-center によって、それらは中心の要素です。これは、$\mathbb{Z}$ の場合は $\mathbb{Z}$ であり、$M_n(K)$ の場合は、$K$ のコピーであるスカラー行列のセットです。 $x_g$ が共役クラスで定数である場合、$K[S_3]$ の要素 $\sum_g x_g g$ はまさに中心になります。グループ $S_3$ には $3$ クラスがあるため、中心のディメンションは $3$ になります。
2. $\theta$ を自然にしましょう。 $\mathbb{Z}/n$ の準同型は、何らかの $c_n \in \mathbb{Z}/n$ を乗算したものです。商マップ $\mathbb{Z}/n \to \mathbb{Z}/m$ の自然性は、$c_n$ および $c_m$ の条件を与えます。 $x \in A$ の次数が $n$ の場合、準同型 $\mathbb{Z}/n \to A$、$1 \mapsto x$ は $\theta_A(x) = c_n x$ を与えます。したがって、$\theta$は家族によって決定されます。逆に、家族を与えて、$nx = 0$ を持つ $n$ に $\theta_A(x) = c_n x$ を置きます。条件により、これは$n$には依存しません。 $x, y \in A$ と $n = \lvert A \rvert$ の場合、$\theta_A(x + y) = \theta_A(x) + \theta_A(y)$ が得られ、$\theta$ は準同型で可換です。

$m$ が奇数の $n = 2^k m$ の場合、$c_n$ を $c_n \equiv 0 \pmod{2^k}$ および $c_n \equiv 1 \pmod m$ を持つクラスにします。これらのクラスは条件を満たします。整数 $c$ がこの族を与える場合、それは $2$ のすべての累乗で割り切れるので、$c = 0$ になります。しかし、$c \equiv 1 \pmod 3$。変換は、有限アーベル群をその奇数次の部分に射影することです。
:::

::: solution exr:mnct-normalize
1. @eq:mnct-cocycleの左側の$\partial \beta(b, c, d) \, \partial \beta(a, bc, d) \, \partial \beta(a, b, c)$に@eq:mnct-coboundaryを挿入します。係数 $\beta(bc, d)$、$\beta(b, c)$、および $\beta(a, bc)$ がキャンセルされ、結果は次のようになります。
$$ \frac{\beta(c, d) \, \beta(b, cd) \, \beta(a, bcd)}{\beta(abc, d) \, \beta(ab, c) \, \beta(a, b)} . $$
右側の $\partial \beta(a, b, cd) \, \partial \beta(ab, c, d)$ では、係数 $\beta(ab, cd)$ がキャンセルされ、結果は同じになります。
2. $a = b = c = d = 1$ の場合、方程式 @eq:mnct-cocycle は $\omega(1, 1, 1)^3 = \omega(1, 1, 1)^2$ となります。
3. $\partial \beta(a, 1, b) = \beta(1, b)/\beta(a, 1)$があります。 $a \neq 1$ と $b \neq 1$ の場合は $\beta(a, 1) = \omega(a, 1, 1)$ と $\beta(1, b) = \omega(1, 1, b)^{-1}$、そして $\beta(a, b) = 1$ とします。 $a = b = 1$ の場合、2 つのルールはパート 2 で一致します。$(a, 1, 1, b)$ の方程式は $\omega(a, 1, b) = \omega(a, 1, 1) \, \omega(1, 1, b)$ を与えます。つまり$\omega(a, 1, b) \, \partial \beta(a, 1, b) = 1$。パート 1 で、$\omega \cdot \partial \beta$ がコサイクルとなり、正規化されます。
:::

::: solution exr:mnct-z3
1. $\zeta^n = 1$ なので、$a$ を同じクラスの $n$ を法とする任意の数値に置き換えることができます。したがって、@eq:mnct-cocycle の左側を右側で割ったものは、$\zeta^x$ になります。
$$ x = b \kappa(c, d) + a \kappa([b + c], d) + a \kappa(b, c) - a \kappa(b, [c + d]) - (a + b) \kappa(c, d) . $$
$b$ が先頭にある条件はキャンセルされます。残るは$a$回
$$ \kappa([b + c], d) + \kappa(b, c) - \kappa(b, [c + d]) - \kappa(c, d) . $$
$\kappa([b + c], d) + \kappa(b, c)$ と $\kappa(b, [c + d]) + \kappa(c, d)$ は両方とも $(b + c + d - [b + c + d])/n$ に等しいため、これは $0$ です。 $\kappa(0, c) = 0$ 以降、コサイクルは正規化されています。
2. @eq:mnct-coboundary により、
$$ N(\partial \beta) = \prod_{j} \frac{\beta(j, 1) \, \beta(1, j + 1)}{\beta(1 + j, 1) \, \beta(1, j)} = 1 , $$
$j$ が実行される場合、$j + 1$ は $\mathbb{Z}/n$ を介して実行されるためです。 $N(\omega_\zeta)$ では、$j = n - 1$ の係数のみが $1$ と異なる可能性があり、それは $\zeta^{\kappa(n - 1, 1)} = \zeta$ です。
3. @prop:mnct-coboundary により、関手は $\omega_\xi/\omega_\zeta$ が共有境界である場合に正確に存在します。この商は$\omega_{\xi/\zeta}$です。境界の場合は、パート 2 で $1 = N(\omega_{\xi/\zeta}) = \xi/\zeta$ になります。
:::

::: solution exr:mnct-cyclic-classes
$(a, b, j, 1)$ に対する方程式 @eq:mnct-cocycle は $\omega(b, j, 1) \, \omega(a, b + j, 1) \, \omega(a, b, j) = \omega(a, b, j + 1) \, \omega(a + b, j, 1)$ です。 $j \in \mathbb{Z}/n$すべてに乗算します。 $\omega(a, b, j)$ と $\omega(a, b, j + 1)$ の製品はキャンセルされ、$F(b) F(a) = F(a + b)$ になります。したがって、$F$ は準同型であり、$N(\omega) = F(1)$ は $N(\omega)^n = 1$ を満たします。マップ $N$ は乗算的であり、@exr:mnct-z3 による共有境界上の $1$ です。したがって、クラスで定義されます。同じ演習により、すべての $n$ の単一根を値として取得します。

$N(\omega) = 1$ の場合、$\omega$ が共有境界であることを示すことが残っています。 @exr:mnct-normalize によって、$\omega$ を正規化することができます。結合境界は $N$ を変更しません。 $F(1) = 1$ 以降、すべての $a$ には $F(a) = 1$ があります。 $0 \le b < n$の場合は$\beta(a, b) = \prod_{j = 0}^{b - 1} \omega(a, j, 1)$とします。次に、すべての $b \in \mathbb{Z}/n$ に対して $\beta(a, b + 1) = \omega(a, b, 1) \, \beta(a, b)$。 $b = n - 1$ の場合、これは $F(a) = 1$ を使用します。 $\beta(a, 1) = \omega(a, 0, 1) = 1$も。ということで$\partial \beta(a, b, 1) = \beta(a, b + 1)/\beta(a, b) = \omega(a, b, 1)$。コサイクル $\omega' = \omega/\partial \beta$ には、すべての $a$ および $b$ 用の $\omega'(a, b, 1) = 1$ があります。 $(a, b, c, 1)$ の方程式は $\omega'(a, b, c) = \omega'(a, b, c + 1)$ となります。つまり、$\omega'(a, b, c) = \omega'(a, b, 1) = 1$、および$\omega = \partial \beta$です。
:::

::: solution exr:mnct-compute-z4
1. `Pentagon(Cyclic(4), Carry(4, k), 4)` は各 $k$ に対して true を返し、`Invariant(4, Carry(4, k), 4)` は $k$ です。 @exr:mnct-z3 では、4 つのコサイクルは 4 つの異なるクラスに分類されます。
2. まさに $11$ 方程式は失敗します。 @eq:mnct-cocycle の 5 つの因子はそれぞれ、$4$ 4 倍の $\omega(1, 1, 1)$ であり、$20$ のケースが得られます。 $(0, 1, 1, 1)$、$(1, 0, 1, 1)$、$(1, 1, 0, 1)$、$(1, 1, 1, 0)$ の場合、変更された値は両側にあり、キャンセルされます。これにより、$8$ 件が削除されます。 $(1, 1, 1, 1)$の場合は左側が2回、$i^2 = -1$ごとに側面が変わります。他の $10$ クワドルには 1 回あります。
:::

::: solution exr:mnct-lean-units
証明は、@thm:mnct-kelly の証明の最後の部分に続きます。ステップ `h1` は $\lambda_{I \otimes I} = 1_I \otimes \lambda_I$、`h2` は $\lambda_I \otimes 1_I = \rho_I \otimes 1_I$ です。補題 `leftUnitor_tensor_hom` は @eq:mnct-kelly-left であり、`whiskerRight_iff` は単位のキャンセルです。

```lean
import Mathlib.CategoryTheory.Monoidal.Category
open CategoryTheory MonoidalCategory

example {C : Type*} [Category C] [MonoidalCategory C] :
    (λ_ (𝟙_ C)).hom = (ρ_ (𝟙_ C)).hom := by
  have h1 : (λ_ (𝟙_ C ⊗ 𝟙_ C)).hom = 𝟙_ C ◁ (λ_ (𝟙_ C)).hom :=
    ((cancel_mono _).1 (leftUnitor_naturality (λ_ (𝟙_ C)).hom)).symm
  have h2 : (λ_ (𝟙_ C)).hom ▷ 𝟙_ C = (ρ_ (𝟙_ C)).hom ▷ 𝟙_ C := by
    rw [← MonoidalCategory.triangle, ← h1, leftUnitor_tensor_hom, Iso.hom_inv_id_assoc]
  exact (whiskerRight_iff _ _).1 h2
```
:::
