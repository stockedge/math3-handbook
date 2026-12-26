---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:kan-induced
1. @eq:kan-counts、$|G \times_H X| = [G : H] \, |X| = 2 \cdot 2 = 4$ による。ここで、$X$ はそれ自体に作用する $H$ であるため、$[g, h] \mapsto g + h$ はそれ自体に作用する $G$ の同型写像であり、$1$ 軌道が存在します。
2. リレーション $(g h, x) \sim (g, h \cdot x)$ は、$x$ を $X$ または $X'$ に保持するため、各クラスは $G \times X$ または $G \times X'$ にあります。 $(g, x)$ のクラスを $G \times_H X$ または $G \times_H X'$ の同じクラスに送信するマップは全単射であり、$G$ のアクションで交換されます。
3. $H = \{e\}$ の場合、条件 $\varphi(h g) = h \cdot \varphi(g)$ はすべてのマップに当てはまります。したがって、$\operatorname{Hom}_H(G, X)$ は、$2^3 = 8$ 要素を含むすべてのマップ $G \to X$ のセットです。
:::

::: answer chk:kan-definition
1. 変換 $\alpha \colon F \Rightarrow S K$ は、$\beta = \alpha K^{-1} \colon F K^{-1} \Rightarrow S$ および $\beta K = \alpha$ を与えます。逆に、$\beta K = \alpha$ は $\beta = \alpha K^{-1}$ を強制法します。したがって、$\beta \mapsto \beta K$ は全単射で、@eq:kan-left と $\eta = 1$ です。右のKan拡張はデュアルです。
2. 空の関手から $S \circ K$ への変換は 1 つだけあります。各コンポーネント $0 \to S(d)$ は一意であるため、定数関手 $0$ から $S$ への変換は 1 つだけです。したがって、@eq:kan-left の両側には 1 つの要素があります。
3. @eq:kan-pointwise の双対により、$(\operatorname{Ran}_K F)(0)$ はオブジェクトが 1 つの $(0 \downarrow K)$ を超える制限となるため、$1$ になります。 $\mathsf{2}$ には射 $1 \to 0$ が存在しないため、$(1 \downarrow K)$ は空で、$(\operatorname{Ran}_K F)(1)$ は終端オブジェクト $2$ です。したがって、$\operatorname{Ran}_K F$ は $0 \to 1$ を $1 \le 2$ に送信します。
:::

::: answer chk:kan-pointwise
1. 各 $c$ の $0 \le K(c)$ であるため、オブジェクトは $x$、$y$、および $z$ となり、それぞれ一意の射 $0 \to K(c)$ を持ちます。射は $3$ 恒等式と $x \to z$ および $y \to z$ です。制限は、$a = c$ および $b = c$ を含むトリプル $(a, b, c)$ のセットであるため、$2$ 要素があります。
2. カテゴリ $(K \downarrow d)$ は空であるため、$(\operatorname{Lan}_K F)(d)$ は $\mathcal{E}$ の初期オブジェクトです。
3. カテゴリ $(i \downarrow \ast)$ は、$G$ の $2$ 要素上の離散カテゴリであるため、$(\operatorname{Lan}_i X)(\ast) = G \times X$ には $6$ 要素があります。二重に、$(\operatorname{Ran}_i X)(\ast)$ は、$3^2 = 9$ 要素を備えた $X$ の $2$ コピーの製品です。
:::

::: answer chk:kan-adjoints
1. カテゴリ $(4 \downarrow G)$ は $\{y : 4 \le 3 y\} = \{2\}$ であり、$Q$ におけるその制限はその最小要素 $2$ です。ということで$(\operatorname{Ran}_G 1_Q)(4) = 2 = \lceil 4/3 \rceil = F(4)$。
2. @thm:kan-adjoints と積関手の $F = \Delta$ および $G$ により、$(A, B) \mapsto A \times B$ は $\operatorname{Lan}_{\Delta} 1_{\mathsf{Set}}$ になります。ユニット $X \to X \times X$ は対角マップ $x \mapsto (x, x)$ です。
3. @eq:kan-pointwise により、$(\operatorname{Lan}_c \{\ast\})(d)$ は各射 $1 \to d$ の 1 点の余積になります。つまり、$0$ では $\varnothing$、$1$ では 1 点、つまり $\operatorname{Hom}(1, -)$ になります。
:::

::: answer chk:kan-density
1. オブジェクトは $(0, b)$、$(1, a)$、および $(1, a')$ です。 $P(u)(a) = P(u)(a') = b$ 以降、恒等式ではない射は $u \colon (0, b) \to (1, a)$ と $u \colon (0, b) \to (1, a')$ になります。
2. 要素のカテゴリには、オブジェクト $(0, v)$ および $(1, e)$ と射 $s, t \colon (0, v) \to (1, e)$ があります。したがって、コリミットは 1 つの区間の両端を 1 つの点に接着し、その結果は円になります。
3. $x$ から $x$ へのエッジは、$\gamma(0) = \gamma(1) = x$ を伴うパス $\gamma \colon [0, 1] \to X$、つまり $x$ でのループです。
:::

::: answer chk:kan-coends
1. 群 $\mathbb{Z}/3$ はアーベル型であるため、各共役クラスには 1 つの要素があり、中心が群全体になります。 coend と end の両方に $3$ 要素があります。
2. coend は $\{1_0, 1_1\}$ で、$\mathcal{C}(1, 0) = \varnothing$ の要素を使用する $u \colon 0 \to 1$ のリレーションまでです。したがって、coend には $2$ 要素があります。末尾は $x_c = 1_c$ を持つ $(x_0, x_1)$ ファミリで、$u$ の条件は $u = u$ を読み取るため、末尾には $1$ 要素 (恒等変換) が含まれます。
3. $(a h', h)$ と $(a, h' h)$ は両方とも $a h' h$ に向かうため、マップ $[a, h] \mapsto a h$ は明確に定義されています。マップ $a \mapsto [a, e]$ は、$[a, h] = [a h, e]$ 以降、その逆になります。
:::

::: answer chk:kan-compute
1. チェーンの各オブジェクト $c$ には 1 つの射 $c \to 2$ があり、$(K \downarrow 2)$ はチェーン自体であり、$3$ オブジェクトと $6$ 射を持ちます。
2. $(0, 1)$ と $(1, 2)$ のコイコライザーは、$0$ と $1$、および $1$ と $2$ を結合します。したがって、Lan の円錐点には $1$ 要素があります。
3. $g \colon d \to e$ と $(e \downarrow K)$ のオブジェクト $(c, a)$ の場合、射 $a \colon e \to K(c)$ は右側のみ $g$ と合成されます。したがって、$a \circ g \colon d \to K(c)$ は $(d \downarrow K)$ のオブジェクトであり、$g \circ a$ は定義されていません。
:::

## 演習

::: solution exr:kan-restriction-functor
$\beta K$ の成分は $\beta_{K(c)}$ であり、射 $K(f)$ では $\beta$ が自然であるため、これらは自然です。次に、各コンポーネントで $(\beta' \circ \beta) K = \beta' K \circ \beta K$ と $1_S K = 1_{S K}$ です。 $G$ セットは @prop:fnt-actions による関手 $\mathsf{B}G \to \mathsf{Set}$ であり、等変写像は変換です。したがって、制限は $i \colon \mathsf{B}H \to \mathsf{B}G$ に対する $i^\ast$ であり、これは関手です。
:::

::: solution exr:kan-colimit-point
@prop:kan-limits により、$\operatorname{Lan}_{!} F$ は $2 + 3 + 4 = 9$ 要素を含む共積であり、単位は 3 つの共射影です。右側の Kan 拡張は $2 \cdot 3 \cdot 4 = 24$ 要素を含む積であり、カウント単位は 3 つの射影です。
:::

::: solution exr:kan-trivial-induced
$(g h, x)$ と $(g, h \cdot x) = (g, x)$ は $(g H, x)$ に向かうため、マップ $[g, x] \mapsto (g H, x)$ は明確に定義されています。マップ $(g H, x) \mapsto [g, x]$ は $[g h, x] = [g, h \cdot x] = [g, x]$ 以来明確に定義されており、その逆です。どちらも$G$のアクションで通勤しています。 $|X| = 3$ の場合、$G$ セットには $3 \cdot 3 = 9$ 要素があり、それぞれ $3$ 要素の $G/H \times \{x\}$ を $3$ で周回します。
:::

::: solution exr:kan-comma-identity
$(1_{\mathcal{D}} \downarrow d)$ のオブジェクトは、$(c, a)$ と $a \colon c \to d$ のペアです。射 $(c, a) \to (d, 1_d)$ は $1_d \circ h = a$ を伴う $h$ であるため、$h = a$ は唯一のものです。したがって、$(d, 1_d)$は端末です。終端オブジェクト $t$ を持つカテゴリに対するコリミットは $t$ の値であるため、@eq:kan-pointwise は $(\operatorname{Lan}_{1} F)(d) = F(d)$ を与え、$\eta$ がアイデンティティになります。同様に、$(d \downarrow 1_{\mathcal{D}})$では$(d, 1_d)$が初期値となり、上限は$F(d)$となります。
:::

::: solution exr:kan-induced-orbits
$H$ はグループであるため、関係 $(g h, x) \sim (g, h \cdot x)$ はすでに同値関係です。つまり、$g \in H$ および $x' = g \cdot x$ のときは、まさに $[g, x] = [e, x']$ になります。各クラス $[g, x] = g \cdot [e, x]$ は $[e, x]$ の軌道上にあります。 $[e, x]$ と $[e, x']$ の軌道は、一部の $g$ の $[e, x'] = [g, x]$ のとき、つまり $x' \in H x$ のときに正確に一致します。これにより軌道の全単射が得られます。また、$g \in H$と$g \cdot x = x$のときはまさに$g \cdot [e, x] = [e, x]$なので、スタビライザーは$H_x$です。軌道安定器全射により、$[e, x]$ の軌道は $G/H_x$ と同型になります。したがって、$[H : H_x] = |H x|$ 以降、$H$ 軌道 $H x$ ごとに 1 つの項を持つ $|G \times_H X| = \sum [G : H_x] = [G : H] \sum [H : H_x] = [G : H] \, |X|$ になります。
:::

::: solution exr:kan-coinduced
$s = (1\,2)$ と $t = (1\,2\,3)$ とします。 $H$ の正しい剰余類は、$H$、$H t$、および $H t^2$ です。マップ $\varphi$ は、値 $(\varphi(e), \varphi(t), \varphi(t^2)) \in \{0, 1\}^3$、次に $\varphi(s g) = 1 - \varphi(g)$ によって固定されます。したがって、$8$ マップがあります。 $(g' \cdot \varphi)(g) = \varphi(g g')$が活動するグループ。 $\{e, t, t^2\}$ 上で一定である 2 つのマップは、$t$ によって固定され、$2$ 要素の 1 つの軌道を形成します。他の $6$ マップは 1 つの軌道を形成し、その上で $S_3$ が自由に動作します。
:::

::: solution exr:kan-discrete-inclusion
カテゴリ $(K \downarrow 0)$ には $(0, 1_0)$ という 1 つのオブジェクトがあるため、$(\operatorname{Lan}_K F)(0) = A$ になります。カテゴリ $(K \downarrow 1)$ は離散的で、オブジェクト $(0, u)$ と $(1, 1_1)$ があるため、$(\operatorname{Lan}_K F)(1) = A \sqcup B$ となり、$u$ 上のマップには $A$ が含まれます。二重に、$(0 \downarrow K)$ には 2 つのオブジェクトがあり、$(1 \downarrow K)$ には 1 つのオブジェクトがあるため、$\operatorname{Ran}_K F$ は投影 $A \times B \to B$ になります。サイズはLanが$2$と$5$、Ranが$6$と$3$です。
:::

::: solution exr:kan-discrete-presheaf
$\operatorname{el}(P)$ の射は $\mathcal{C}$ の射なので恒等式であり、$\operatorname{el}(P)$ は離散です。離散カテゴリに対するコリミットは共積です。したがって、@eq:kan-density は、$\mathsf{y}(c)$ の $|P(c)|$ コピーを含む $P \cong \coprod_c \coprod_{p \in P(c)} \mathsf{y}(c)$ を読み取ります。
:::

::: solution exr:kan-end-nat-compute
この製品には、$2^2 \cdot 2 = 8$ ファミリ $(\alpha_0, \alpha_1)$ があります。 $u$ の条件は $G(u) \circ \alpha_0 = \alpha_1 \circ F(u)$、つまり $x$ の両方で $\alpha_0(x) = \alpha_1(0)$ です。したがって、$\alpha_0$ は値 $\alpha_1(0)$ で定数であり、最後には $2$ ファミリがあります。
:::

::: solution exr:kan-adjoint-pointwise
各 $F$ の @thm:kan-pointwise の限界を選択し、その結果を $(\operatorname{Lan}_K F, \eta^F)$ とします。 $\tau \colon F \Rightarrow F'$ の場合、@eq:kan-left は $(\operatorname{Lan}_K \tau) K \circ \eta^F = \eta^{F'} \circ \tau$ を持つ $\operatorname{Lan}_K \tau$ を 1 つだけ提供します。この一意性により、$\operatorname{Lan}_K(\tau' \circ \tau) = \operatorname{Lan}_K \tau' \circ \operatorname{Lan}_K \tau$ および $\operatorname{Lan}_K 1 = 1$ が得られます。各 $(\operatorname{Lan}_K F, \eta^F)$ は $F$ から $K^\ast$ へのユニバーサル矢印であるため、@thm:adj-universal-arrows は $\operatorname{Lan}_K \dashv K^\ast$ となり、単位は $\eta$ になります。
:::

::: solution exr:kan-ran-pointwise
各 $d$ について、$(R(d), \rho^d)$ を $(d \downarrow K)$ に対する $F \circ P_d$ の制限とします。 $g \colon d \to d'$ の場合、$(d' \downarrow K)$ のオブジェクト $(c, a)$ 上のファミリ $\rho^d_{(c, a \circ g)}$ は円錐であり、$R(g) \colon R(d) \to R(d')$ は $\rho^{d'}_{(c, a)} \circ R(g) = \rho^d_{(c, a \circ g)}$ との一意の射です。一意性により、$R$ は関手になります。 $\varepsilon_c = \rho^{K(c)}_{(c, 1_{K(c)})}$を入れてください。 $S$ と $\alpha \colon S K \Rightarrow F$ が与えられると、射 $\alpha_c \circ S(a) \colon S(d) \to F(c)$ は $F(h) \circ \alpha_c \circ S(a) = \alpha_{c'} \circ S(K(h) \circ a)$ なので円錐を形成します。したがって、$\rho^d_{(c, a)} \circ \beta_d = \alpha_c \circ S(a)$ を持つ $\beta_d$ は 1 つだけ存在します。 $R(g) \circ \beta_d$ と $\beta_{d'} \circ S(g)$ は両方とも、それぞれの $\rho^{d'}_{(c, a)}$ の後に $\alpha_c \circ S(a \circ g)$ を与えるため、$\beta$ は自然です。 $(c, 1_{K(c)})$ では、$\varepsilon_c \circ \beta_{K(c)} = \alpha_c$ が得られます。逆に、$\beta$と$\varepsilon \circ \beta K = \alpha$はそれぞれ$\rho^d_{(c, a)} \circ \beta_d = \varepsilon_c \circ R(a) \circ \beta_d = \varepsilon_c \circ \beta_{K(c)} \circ S(a)$を満たしますので上記になります。
:::

::: solution exr:kan-density-covariant
関手 $F$ は、$\mathcal{C}^{\mathrm{op}}$ のプリシーフです。そのため、要素の圏の射 $(c', p') \to (c, p)$ は、$\mathcal{C}$ と $F(f)(p) = p'$ の射 $f \colon c \to c'$ になります。これは、@def:yon-elements という意味での $\operatorname{el}(F)$ の射 $(c, p) \to (c', p')$ であるため、インデックス カテゴリは $\operatorname{el}(F)^{\mathrm{op}}$ になります。 $\mathcal{C}^{\mathrm{op}}$ 上の $c$ の表現可能なプレシーフは $\operatorname{Hom}_{\mathcal{C}}(c, -)$ です。したがって、$\mathcal{C}^{\mathrm{op}}$ の @thm:kan-density は、$\operatorname{el}(F)^{\mathrm{op}}$ よりも $F \cong \operatorname{colim} \operatorname{Hom}(c, -)$ になります。 $(c, p)$ での共投影は、@cor:yon-covariant の変換 $f \mapsto F(f)(p)$ です。
:::

::: solution exr:kan-yoneda-unique
パート 2 では、コリミット @eq:kan-realization から $e$ への射はココネです。これは、$f \colon (c, p) \to (c', p')$ ごとに $\varphi_{(c', p')} \circ F(f) = \varphi_{(c, p)}$ を備えたファミリー $\varphi_{(c, p)} \in \mathcal{E}(F(c), e) = R(e)(c)$ です。 $P(f)(p') = p$の場合、条件は$R(e)(f)(\varphi_{(c', p')}) = \varphi_{(c, p)}$となります。したがって、ファミリー $p \mapsto \varphi_{(c, p)}$ は自然な変換 $P \Rightarrow R(e)$ であり、各変換で 1 つのココネが与えられます。 $P$ と $e$ では全単射が自然です。

ここで、@exr:kan-adjoint-pointwise と同様に、@eq:kan-left の一意性による $F$ の関手である $\Phi(F) = \operatorname{Lan}_{\mathsf{y}} F$ を置きます。 @thm:kan-yoneda-extension による左随伴であるため、限界が保存されます。 $\Psi(L) = L \circ \mathsf{y}$を入れてください。ユニットはパート 1 で $F \cong \Psi \Phi(F)$ を与え、$F$ では自然です。パート 3 は $\Phi \Psi(L) \cong L$ を与えます。この同型は、@eq:kan-left を同型 $L \circ \mathsf{y} \cong L \circ \mathsf{y}$ に適用したものであるため、$L$ では自然です。コリミットを保持する関手は完全なサブ圏を形成するため、$\Phi$ と $\Psi$ は逆等価です。
:::

::: solution exr:kan-prove-adjoints
マップ $\beta_Y$ は $A G(Y)$ から $S(Y)$ に進み、自然な変換の複合体として $Y$ では自然です。 $\eta_X$ における $\alpha$ の自然性と、@thm:adj-unit-counit の三角形恒等性 $\varepsilon_{F(X)} \circ F(\eta_X) = 1$ は次のようになります。
$$ \beta_{F(X)} \circ A(\eta_X) = S(\varepsilon_{F(X)}) \circ S F(\eta_X) \circ \alpha_X = \alpha_X . $$
つまり、$\beta F \circ A \eta = \alpha$。逆に、$\beta'$ を $\beta' F \circ A \eta = \alpha$ による任意の変換とします。もう一方の三角形の恒等性 $G(\varepsilon_Y) \circ \eta_{G(Y)} = 1$ と $\varepsilon_Y$ における $\beta'$ の自然性は次のようになります。
$$ \beta'_Y = \beta'_Y \circ A G(\varepsilon_Y) \circ A(\eta_{G(Y)}) = S(\varepsilon_Y) \circ \beta'_{F G(Y)} \circ A(\eta_{G(Y)}) = S(\varepsilon_Y) \circ \alpha_{G(Y)} . $$
つまり、$\beta' = \beta$。
:::

::: solution exr:kan-realization
$F$ が $[n]$ を標準シンプレックス $\Delta^n = \{t \in \mathbb{R}^{n+1} : t_i \ge 0, \sum t_i = 1\}$ に送信し、モノトーン マップを頂点のアフィン マップに送信します。 @eq:kan-realization によって、単純集合 $X$ の実現は、面と縮退に沿って接着された、$X$ の $n$ 単純 $x$ ごとに 1 つずつ、単純 $\Delta^n$ の極限となります。 $X = \mathsf{y}([n])$ の場合、要素のカテゴリには終端オブジェクト $([n], 1_{[n]})$ があるため、コリミットは $\Delta^n$ になります。 @thm:kan-yoneda-extension のパート 2 により、右随伴は空間 $T$ を $n$ 単純集合 $\operatorname{Hom}(\Delta^n, T)$ を持つ単純集合 (特異複合体) に送信します。
:::

::: solution exr:kan-nerve
@thm:kan-yoneda-extension、$R(\mathcal{A})([n]) = \operatorname{Hom}([n], \mathcal{A})$、$n$の文字列のパート2により、$\mathcal{A}$の合成可能射。これが神経です。神経のマップはオブジェクトをオブジェクトに、射を射に送信し、$2$ 単純化により合成を維持するように強制法されます。 $n$ シンプレックスは $n$ エッジによって固定されるため、マップは正確に 1 つの関手から得られ、神経は完全に忠実になります。左随伴は、$X$ のシンプライス上のチェーン $[n]$ の極限です。各チェーン $[n]$ は、そのエッジ $i \to i + 1$ によって生成されます。したがって、コリミットは、$1$ シンプレックスによって生成されたカテゴリであり、エッジ $f$、$g$、および $h$ を持つ各 $2$ シンプレックスの $h = g \circ f$ と、縮退した各 $1$ シンプレックスでアイデンティティが生成されます。
:::

::: solution exr:kan-compute
プログラムは、テスト `TestCoequalizerAsLan` と同様に $K$ とランダム マップを構築し、`Lan` と `Ran` を呼び出し、`L.Size[2]` を `finlim.Coequalizer` からのカウントと比較します。 $2$ から $0$ または $1$ への射は存在しないため、$(2 \downarrow K)$ は空です。空のカテゴリに対する制限は終端オブジェクトであるため、$2$ の Ran には 1 つの要素があります。
:::

::: solution exr:kan-lean
付属品は `L.lanAdjunction H` です。

```lean
import Mathlib.CategoryTheory.Functor.KanExtension.Adjunction
open CategoryTheory

example {C D H : Type*} [Category C] [Category D] [Category H] (L : C ⥤ D)
    [∀ F : C ⥤ H, L.HasLeftKanExtension F] :
    Nonempty (L.lan ⊣ (Functor.whiskeringLeft C D H).obj L) :=
  ⟨L.lanAdjunction H⟩
```

付属はデータであり、`lanAdjunction` は計算できないため、ステートメントでは `Nonempty` を使用します。

:::
