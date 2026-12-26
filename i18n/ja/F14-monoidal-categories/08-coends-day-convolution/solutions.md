---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cody-opening
1. 4つ目。現在は $(x g, y) \sim (x, y)$ なので、クラスは $Y$ の要素を持つ $X$ の軌道であり、これらのうち $2 \cdot 2$ があります。
2. $(x, h) \sim (x h, 1)$ があるため、各クラスにはそのようなペアが含まれます。マップ $(x, h) \mapsto x h$ はクラス上で定数であるため、$(x, 1) \sim (x', 1)$ は $x = x'$ を与えます。
3. なし。結果は、セット $W(c) \times F(c)$ の素結合になります。
:::

::: answer chk:cody-ends
1. オブジェクト $T(c, c)$ の積および余積。条件はありません。
2. 関手 $T$ は、往復する $G$ の左右のアクションを持つセット $S$ です。 2 つのマップ $S \to \prod_{g \in G} S$ は、$s \mapsto (g s)_g$ と $s \mapsto (s g)_g$ です。最後は$g$全てに$g s = s g$を加えた$s$のセットです。
3. $S(b, b')$ への射は $w_a^{b, b'}$ との合成によって決定されるという文の場合。このようにして、$u$ がウェッジであることがわかります。
:::

::: answer chk:cody-co-yoneda
1. 射 $1 \to 0$ がないため、ペアは $(1, p)$、$(1, q)$、$(1, r)$ となり、何も識別されません。コエンドは$F(0)$です。
2. $(1_a, h s)$ のペア。
3. ルール 1 により、セットは $\int_x \mathsf{Set}(\mathcal{C}(x, a), S)$ になります。値 $S$ を持つ $\mathcal{C}^{\mathrm{op}}$ の定数関手のルール 4 により、これは $S$ になります。したがって、coend から $S$ へのマップは、点から $S$ へのマップと同じであり、ルール 6 により、coend は点になります。
:::

::: answer chk:cody-tensor
1. $w \in W(1)$ および $x \in F(0)$ の場合、最初のセットの $(w f, x)$ と 2 番目のセットの $(w, f x)$ を識別します。
2. $\operatorname{tr}(g f) = 3 + 8 = 11$。行列 $f g$ には行 $(3, 4)$ と $(6, 8)$ があり、そのトレースは $3 + 8 = 11$ です。
3. マトリックス ユニットからすべての $h$、および $v_K(\delta_{ij}) = \delta_{ij} z$ への移行先。
:::

::: answer chk:cody-profunctors
1. $\mathcal{C}$ 上のプリシーフ $P$、および関手 $Q \colon \mathcal{C} \to \mathsf{Set}$。合成は因子の次数までのセット $P \otimes_{\mathcal{C}} Q$ です。
2. 通勤用の左アクション$G$と右アクション$H$のセットです。
3. 1つ。 $g \colon u \to v$、$q \in Q(x, u)$、$p \in P(v, 1)$とします。次に、$g q \otimes p = q \otimes p g$ なので、$u$ を通過する方法と $v$ を通過する方法は同じ要素です。
:::

::: answer chk:cody-karoubi
1. 状態は$d \circ 1_A \circ d = 1_A$、左側が$d$です。
2. $r e = r s r = r$ と $e s = s$ があるので、$r \colon (A, e) \to (B, 1)$ と $s \colon (B, 1) \to (A, e)$ は射です。それらの複合体は $s r = e$ と $r s = 1$ で、2 つのオブジェクトのアイデンティティです。
3. $e^2 = e$ はグループ内で $e = 1$ を与えるので、同型までは $\mathsf{B}G$ です。
:::

::: answer chk:cody-day
1. $(0, 3, 1, 6, 2)$。
2. $J$ には次数 $0$ の要素が 1 つあり、$\mathsf{y}(n)$ には次数 $n$ の要素が 1 つあります。パート 4 には $\mathsf{y}(m) * \mathsf{y}(n) \cong \mathsf{y}(m + n)$ と記載されています。パワーシリーズの場合は$t^m t^n = t^{m + n}$です。
3. $2^n$。要素は $U$ のサブセット $S$ です。
:::

::: answer chk:cody-universal
1. $3^4 = 81$、長さ $4$ のワード。
2. マップ $j_x \otimes j_y$ が coend の構造マップであるというステートメントについて。これにより、$\widehat\varphi$ と公理のジェネレーターのテストが得られます。 $L(V) \otimes L(W)$に再度使用されます。
3. 2 つの辺 $L(V) \otimes L(W)$ と $L(V * W)$ は、$V$ と $W$ でコリミットを保持しており、各プレシーフは表現可能なプレシーフのコリミットです。表現可能なプレシーブの場合、構造マップは仮定による同型写像であるため、すべてに 1 つです。ユニットは$\mathsf{y}(I)$です。
:::

## 演習

::: solution exr:cody-constant
$f \colon c \to c'$ の場合、マップ $T(f, c)$ はアイデンティティであり、$T(c', f) = D(f)$ です。したがって、カウエッジ条件は $v_c = v_{c'} \circ D(f)$ であり、カウエッジは $D$ の下のココネです。ウェッジ条件は$D(f) \circ w_c = w_{c'}$で、ウェッジは$D$以上のコーンです。普遍的なものは限界と限界です。
:::

::: solution exr:cody-end-hom
@prop:kan-end-nat によって、最後は一連の自然変換 $F \to G$ になります。これらは、マップ $u \colon \{p, q, r\} \to \{1, 2, 3\}$ および $v \colon \{s, t\} \to \{m, n\}$ と $f u(x) = v(f x)$ のペアです。最初に $v(s)$ を選択します。 $v(s) = m$ を超える $u(p), u(q)$、および $v(s) = n$ を超える $2^2$ の選択肢があります。 $u(r)$ の場合、$v(t) = m$ よりも $2$ の選択肢があり、$n$ よりも 1 つの選択肢があります。全部で $(4 + 1)(2 + 1) = 15$ 要素があります。
:::

::: solution exr:cody-cauchy-product
1. $(1, 3, 3, 4, 6, 3)$。チェック: 合計は $20 = 4 \cdot 5$ です。
2. $(0, 3)$ のペアは $1 \cdot 3$ 要素を与え、$(1, 2)$ は何も与えず、$(2, 1)$ は $1 \cdot 1$ を与えます。全部で$4$があります。
:::

::: solution exr:cody-idempotents
4 つのマップのうち、交換は冪等ではありません。 ID と 2 つの定数マップ $k_1$ および $k_2$ です。したがって、エンベロープにはオブジェクト $(\ast, 1)$、$(\ast, k_1)$、および $(\ast, k_2)$ があります。 $k_i k_j = k_i$ から、反対方向の $k_2 \colon (\ast, k_1) \to (\ast, k_2)$ と $k_1$ が互いに逆であることがわかります。 $k_1$ は点を介して分割されるため、エンベロープはすべてのマップのセット $\{1, 2\}$ および $\{1\}$ のカテゴリに相当します。
:::

::: solution exr:cody-ring-tensor
$T$ からアーベル群 $Z$ へのカウエッジは、すべての $r$ に対する $v(m r \otimes n) = v(m \otimes r n)$ との準同型 $v \colon M \otimes_{\mathbb{Z}} N \to Z$ です。バランスマップ$M \times N \to Z$(@def:tnsm-balanced-map)と同じです。 @thm:tnsm-universalでは準同型$M \otimes_R N \to Z$と同じです。したがって、商マップを含む $M \otimes_R N$ は coend の普遍的な性質を持ちます。
:::

::: solution exr:cody-loops-group
1. ここは$T(x', x) = F(x) \times \mathcal{C}(x', x)$。 $f \in G$ および $(s, l) \in X \times G$ の場合、coend は $T(f, x)(s, l) = (s, l f)$ と $T(x', f)(s, l) = (f s, f l)$ を識別します。 $k = l f$を入れてください。次に、$(s, k) \sim (f s, f k f^{-1})$、これらはすべて識別です。
2. $G$の共役クラスの集合です。 $S_3$ には $3$ があります。
3. このグループは可換であるため、$G$ は最初の要素にのみ作用します。 $X$ 上には $2$ 軌道があり、したがって $2 \cdot 2 = 4$ 要素があります。
:::

::: solution exr:cody-matrices
$A$ から $B$ までの識別子は、条件なしのセット $P(b, a)$ のファミリーであり、行 $B$ と列 $A$ を持つ行列です。複合にはエントリ $\coprod_b Q(c, b) \times P(b, a)$ があり、余積と集合の積を含む行列積になります。

$P$ に右随伴項を持たせます。 @prop:cody-representable による右随伴を持つ要素 $a$ の代置子 $\mathsf{1} \to A$ を使用して $P$ を構成します。関手と同様に左随伴体が構成されるため、列 $P(-, a)$ は、右随伴体を備えた $\mathsf{1}$ から $B$ への対向子になります。 $B$ の唯一の冪等はアイデンティティであるため、@prop:cody-cauchy によって、一部の $b$ では列は $B(-, b)$ になります。したがって、各列には 1 つの要素を持つエントリが 1 つだけあり、他のすべてのエントリは空です (マップ $F$ の場合は $P \cong F_*$)。逆に、各 $F_*$ には右随伴物があります。
:::

::: solution exr:cody-projective
モジュール $R^n$ は、$e(R^n)$ と $(1 - e)(R^n)$ の直接和です。したがって、$e(R^n)$ は射影的であり、有限に生成されます。

射 $f \colon (R^m, d) \to (R^n, e)$ は $f = e f$ を持つため、写像 $d(R^m) \to e(R^n)$ に限定されます。これは関手です。 $f = f d$ は $d(R^m)$ の値によって決定されるため、これは忠実です。満杯です。$h \colon d(R^m) \to e(R^n)$ の場合、マップ $f(x) = h(d x)$ は $e f d = f$ を満たし、$h$ に制限されます。 @thm:proj-equivalent により、有限に生成された射影モジュールは、いくつかの $R^n$ の直接加数であるため、冪等のイメージになります。ここでは @thm:eqv-criterion を使用します。
:::

::: solution exr:cody-double-dual
@prop:kan-end-nat と $U = V^*$ の全単射により、自然な変換は次のようになります。
$$ \int_V \operatorname{Hom}_K(V, \operatorname{Hom}_K(V^*, K)) \cong \int_V \operatorname{Hom}_K(V^*, V^*) . $$
空間のカテゴリは大きいですが、これから示すように、自然な変換がセットを形成するため、@prop:kan-end-nat の証明は依然として機能します。右側は、関手 $\operatorname{Hom}_K(-, K)$ からそれ自体までの線形コンポーネントを含む自然な変換で構成されます。米田補題によれば、この関手の各自然変換は、線形マップ $t \colon K \to K$ の場合は $g \mapsto t \circ g$、スカラー $t$ であり、これらのコンポーネントは線形です。したがって、セットは$K$です。 $t = 1$ の場合、$V^*$ の ID があります。 $v \mapsto (g \mapsto g(v))$、@thm:fnt-double-dualのマップに対応します。他のものはすべてその倍数です。
:::

::: solution exr:cody-unit
$$ \begin{aligned} (J * F)(c) &= \int^{a, b} \mathcal{A}(a \otimes b, c) \times \mathcal{A}(I, a) \times F(b) \cong \int^b \Bigl( \int^a \mathcal{A}(a \otimes b, c) \times \mathcal{A}(I, a) \Bigr) \times F(b) \\ &\cong \int^b \mathcal{A}(I \otimes b, c) \times F(b) \cong \int^b \mathcal{A}(b, c) \times F(b) \cong F(c) . \end{aligned} $$
ステップは、ルール 2 とルール 3、プリシーフ $a \mapsto \mathcal{A}(a \otimes b, c)$ の形式 @eq:cody-co-yoneda-presheaf のルール 4、同型 $\lambda_b$ のルール 5、およびルール 4 です。$c = I \otimes b$ の場合、要素 $1_I * x$ は $(1_{I \otimes b}, 1_I, x)$ のクラスです。 $(1_{I \otimes b}, x)$、次に $(\lambda_b^{-1}, x)$、そして $\lambda_b^{-1} x$ に進みます。
:::

::: solution exr:cody-compute
パッケージ `species` の関数 `Coend` は、ペアごとに 1 つの親を格納するリストを使用してこれを実行します。最初の例には $3$ クラスがあり、矢印が 1 つの例には $2$ があります。ルールは $(g^{-1} x, y) \sim (x, g y)$、つまり $(x, y) \sim (g x, g y)$ となり、クラスはサブセットのペア上の $S_4$ の軌道になります。 $3$、交差点のサイズ $2$、$1$、$0$ ごとに 1 つあります。
:::

::: solution exr:cody-lean
```lean
import Mathlib.CategoryTheory.Types.Basic
open CategoryTheory

example {C : Type*} [Category C] (F : C ⥤ Type*) (a : C) {Z : Type*}
    (v : ∀ x, (x ⟶ a) → F.obj x → Z)
    (hv : ∀ x y (g : x ⟶ y) (h : y ⟶ a) (s : F.obj x),
      v x (g ≫ h) s = v y h (F.map g s)) :
    ∃! u : F.obj a → Z, ∀ x (h : x ⟶ a) (s : F.obj x),
      u (F.map h s) = v x h s := by
  refine ⟨v a (𝟙 a), fun x h s => ?_, fun u hu => funext fun s => ?_⟩
  · simpa using (hv x a h (𝟙 a) s).symm
  · simpa using hu a (𝟙 a) s
```

匿名コンストラクターの最初の部分は $u = v_{a, 1}$ です。第 2 部と第 3 部は、@thm:cody-co-yoneda の証明における存在と独自性です。
:::

::: solution exr:cody-rooted-trees
1. $r$ を $U$ 上のルート化されたツリーのルートとします。 $r$ とそのエッジを削除します。残りは接続された部分に分割され、それぞれの部分で $r$ に接続された頂点がルートになります。ここは$U \setminus \{r\}$の森です。逆に、新しいポイント $r$ をフォレストのすべてのルートに結合します。 2 つのステップは互いに逆であり、ラベルの変更が考慮されます。 @eq:cody-species とは、$\{r\}$ と $U \setminus \{r\}$ 上のフォレストのペアが $(X * E(T))(U)$ の要素になります。
2. パート 1 では $t_n = n f_{n - 1}$ が得られます。 $n \ge 1$ については、点 $n$ を含む森のブロックを確認します。 $k$ ポイントがある場合は、$\binom{n - 1}{k - 1}$ の選択肢があります。それで
$$ f_n = \sum_{k = 1}^{n} \binom{n - 1}{k - 1} \, t_k \, f_{n - k} , \qquad f_0 = 1 . $$
これにより、$t_1 = 1$ と $f_1 = 1$ が得られます。次に$t_2 = 2$と$f_2 = 1 + 2 = 3$。次は$t_3 = 9$と$f_3 = 3 + 2 \cdot 2 \cdot 1 + 9 = 16$。最後は$t_4 = 4 \cdot 16 = 64$。
:::

::: solution exr:cody-morita
$P = \Phi(R)$を入れてください。 $r \in R$ の場合、左側の乗算 $l_r \colon R \to R$ は右側のモジュールのマップであり、$r p = \Phi(l_r)(p)$ は $P$ をバイモジュールにします。 $m \in M$ の場合は、$h_m \colon R \to M$、$r \mapsto m r$ とします。地図
$$ \theta_M \colon M \otimes_R P \to \Phi(M) , \qquad m \otimes p \mapsto \Phi(h_m)(p) , $$
$h_{m r} = h_m \circ l_r$ であるため、明確に定義されており、$M$ では自然です。これは、@prop:cody-tensor-hom の拡張機能の追加形式です。 $M = R$の同型写像です。両辺は等価であるため、直接和とコーカーネル $\Phi$ を維持します。各 $M$ は空きモジュール間のマップのコアカーネルであるため、$\theta_M$ は各 $M$ の同型写像です。同様に$\Psi \cong - \otimes_S Q$と$Q = \Psi(S)$。

現在は $M \cong \Psi(\Phi(M)) \cong M \otimes_R (P \otimes_S Q)$、当然 $M$ になります。 $M = R$ の場合、これは正しいモジュールの同型 $R \cong P \otimes_S Q$ です。マップ $l_r$ では当然なので、バイモジュールの 1 つです。他の同型写像は $\Phi \circ \Psi$ から見つかります。
:::

::: solution exr:cody-graded-hom
1. マップ $V * W \to Z$ は、すべての $a$ および $b$ に対するマップ $V_a \otimes W_b \to Z_{a b}$ のファミリーです。それで
$$ \operatorname{Hom}(V * W, Z) = \prod_{a, b} \operatorname{Hom}(V_a \otimes W_b, Z_{a b}) \cong \prod_a \operatorname{Hom} \Bigl( V_a, \prod_b \operatorname{Hom}(W_b, Z_{a b}) \Bigr) . $$
したがって、$[W, Z]_a = \prod_b \operatorname{Hom}(W_b, Z_{a b})$。反対側は $V$ を修正します。 $V * -$ の右随伴には、次数 $b$ に $\prod_a \operatorname{Hom}(V_a, Z_{a b})$ の部分があります。
2. 有限群の場合、積は直接和になります。有限次元 $\operatorname{Hom}(W_b, Z_{a b}) \cong Z_{a b} \otimes W_b^*$ (@thm:hadj-dual-tensor) の場合。 $c = a b$と$d = b^{-1}$を入れます。次に、$c d = a$ と $W_b^* = (W^{\vee})_d$ なので、$b$ の合計は $(Z * W^{\vee})_a$ になります。
:::

::: hint exr:cody-monoidal-adjunction
付加物は @prop:cody-tensor-hom で、$\widehat{F}$ は強いモノイドです。 @thm:mnct-adjoint により、強いモノイド関手の右随伴は緩いモノイドとなり、ユニットとカユニットはモノイドになります。構造マップを見つけるには、$u * v$、$u \colon F(a) \to Z$、$v \colon F(b) \to Z'$ の定義に従ってください。結果は
$$ N(Z) * N(Z') \to N(Z \otimes Z') , \qquad u * v \mapsto (u \otimes v) \circ \varphi_{a, b}^{-1} , $$
そして、ユニット $J \to N(I)$ は $1_I$ を $\varphi_0^{-1}$ に送信します。 @thm:cody-day のように、ジェネレーターでこれらの式の公理を確認することもできます。
:::
