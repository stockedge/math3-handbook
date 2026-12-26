---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:mcc-opening
1. $f \colon V \to W$ を線形とします。続いて$f(\lambda(c \otimes v)) = f(c v) = c f(v) = \lambda((1_K \otimes f)(c \otimes v))$。純粋なテンソルは $K \otimes V$ にまたがるので、$f \circ \lambda_V = \lambda_W \circ (1_K \otimes f)$ になります。
2. スワップにより、$e_1 \otimes e_1$ と $e_2 \otimes e_2$ が修正され、$e_1 \otimes e_2$ と $e_2 \otimes e_1$ が交換されます。そのマトリックスには、$(1, 0, 0, 0)$、$(0, 0, 1, 0)$、$(0, 1, 0, 0)$、および $(0, 0, 0, 1)$ の行があります。
3. $F(X) = X + 1$ と $G(X) = X \times \{0, 1\}$ を考えてみましょう。 $|X| = n$ 有限、$|G(F(X))| = 2 n + 2$ および $|F(G(X))| = 2 n + 1$ の場合、2 つの関手はどの有限集合でも同型ではありません。
:::

::: answer chk:mcc-monoidal
1. $\alpha((a, b), c) = (a, (b, c))$、$\lambda(\ast, a) = a$、$\rho(a, \ast) = a$。 $((a, \ast), b)$ では、@eq:mcc-triangle の左側は $(a, (\ast, b))$、次に $(a, b)$ を与え、右側は $(a, b)$ を与えます。
2. $A \otimes B = \begin{pmatrix} 1 B & 2 B \end{pmatrix}$、行 $(0, 1, 0, 2)$ および $(1, 0, 2, 0)$ を含む $2 \times 4$ 行列。つまり、$4 = 2 \cdot 2$ から $2 = 1 \cdot 2$ への射です。
3. 離散圏には他の射が存在しないため、3 つすべてが恒等式 $1_{a b c}$、$1_a$、$1_a$ になります。
:::

::: answer chk:mcc-coherence
1. 5 つのオブジェクトに $\frac{1}{5} \binom{8}{4} = 14$ ブラケットがあります。長いパスは、$((W X) Y) Z$、$(W (X Y)) Z$、$W ((X Y) Z)$、および $W (X (Y Z))$ を通過します。
2. 左側は、$(a \otimes c) \otimes b$ を $a \otimes (c \otimes b)$ に送信し、次に $a \otimes c b$ に送信します。右側は$c a \otimes b$に送信します。どちらも $c (a \otimes b)$ に等しくなります。
3. $(F, \varphi, \varphi_0)$ と $(G, \psi, \psi_0)$ は緩めにして、$\chi_{A, B} = G(\varphi_{A, B}) \circ \psi_{F(A), F(B)}$ と $\chi_0 = G(\varphi_0) \circ \psi_0$ を置きます。そうすると$\chi$が自然です。 $\chi$ の結合法則では、$\psi$ の自然性によって $G(\varphi_{A, B}) \otimes 1$ を $\psi$ を越えて移動し、$G$ を $F$ の法則に適用し、次に $G$ の法則を使用して、$\psi$ を戻します。単位の法則も同様です。
:::

::: answer chk:mcc-braided
1. 左側は、$((a, b), c)$ を $(a, (b, c))$、$((b, c), a)$、$(b, (c, a))$ に送信します。右側はそれを $((b, a), c)$、$(b, (a, c))$、$(b, (c, a))$ に送信します。
2. $\sigma(u \otimes v) = v \otimes u$、$\sigma(v \otimes w) = - w \otimes v$、そして $u \otimes w$ が奇数なので、$\sigma(v \otimes (u \otimes w)) = - (u \otimes w) \otimes v$。
3. $\sigma_{1, A}(\ast, a) = (a, \ast)$、および$\rho_A^{-1}(\lambda_A(\ast, a)) = \rho_A^{-1}(a) = (a, \ast)$。
:::

::: answer chk:mcc-monoid-objects
1. @thm:mcc-monoid-objects により、これらはモノイド $\{e, x\}$ になります。 $x^2 = e$ (乗算すると $\mathbb{Z}/2$ が得られます)、または $x^2 = x$ (掛け算で $\{1, 0\}$ が得られます) のいずれか。つまり、同型写像までは 2 つあります。
2. $K^{(M)}$ には、$e_1 e_1 = e_1$、$e_1 e_x = e_x e_1 = e_x$、および $e_x e_x = e_1$ を備えた基本 $e_1, e_x$ があります。これは、$\mathbb{Z}/2$ の群代数であり、$K[t]/(t^2 - 1)$ と同型です。
3. $T(\mu_X)$ は $(2, \mu_X(2, (1, b))) = (2, (0, b))$ を与え、次に $\mu_X$ は $(2, b)$ を与えます。
:::

::: answer chk:mcc-closed
1. $\varphi(h)(u)$ は線形形式 $v \mapsto u_1 v_1 + u_2 v_2$ であり、双対基底では $u_1 e_1^\ast + u_2 e_2^\ast$ になります。したがって、$\varphi(h)$ の行列が恒等式になります。
2. $\hat{f}(0) = (0, 1)$、$\hat{f}(1) = (1, 2)$、$\hat{f}(2) = (2, 0)$。
3. $U \Rightarrow \varnothing$は$(-\infty, 0]$、$(-\infty, 0)$の内装です。 $U$ との結合は $\mathbb{R} \setminus \{0\}$ であるため、法則 $a \vee \neg a = 1$ は失敗します。
:::

::: answer chk:mcc-lambda
1. $y : B, x : A$ のコンテキストでは、用語 $\langle x, y \rangle$ は $\langle \pi_2, \pi_1 \rangle \colon [B] \times [A] \to [A] \times [B]$ であり、答えはその転置です。 $\mathsf{Set}$ では、$y$ をマップ $x \mapsto (x, y)$ に送信します。
2. $[\operatorname{fst} \langle x, y \rangle] = \pi_1 \circ \langle \pi_1, \pi_2 \rangle = \pi_1 = [x]$。
3. このタイプでは、$b \wedge a \le a$ 以降、4 つの選択肢すべてに対して $a \Rightarrow (b \Rightarrow a) = 1$ が与えられます。この項は射 $1 \to 1$ のみです。
:::

## 演習

::: solution exr:mcc-set-sum
$(A + B) + C$ の要素は $(0, (0, a))$、$(0, (1, b))$、$(1, c)$ で、$\alpha$ はそれらを $(0, a)$、$(1, (0, b))$、$(1, (1, c))$ に送信します。ユニターは$\lambda(1, a) = a$と$\rho(0, a) = a$です。これらは @sec:mcc-monoidal の 2 番目のインスタンスの余積マップであるため、五角形が成り立ちます。 $(A + \varnothing) + B$ の要素は $(0, (0, a))$ と $(1, b)$ です。 @eq:mcc-triangle の両側が $(0, a)$ と $(1, b)$ に送信します。
:::

::: solution exr:mcc-set-monoid
最大値は結合的であり、$\max(0, a) = \max(a, 0) = a$ であるため、3 つの方程式が成り立ちます。最小値は $\min(0, 1) = 0 \ne 1$ なので、最初の単位の法則は失敗します。最小値の単位は $2$ です。
:::

::: solution exr:mcc-set-hom
マップ $g \mapsto g(\ast)$ は全単射 $B^1 \to B$ です。マップ $A \to 1$ とマップ $\varnothing \to B$ は 1 つだけあります。 $B^A$ には $3^2 = 9$ 要素と $\operatorname{ev}(g, 1) = g(1) = 0$ があります。
:::

::: solution exr:mcc-discrete
射では $1_m \otimes 1_n = 1_{m n}$ なので、$\otimes$ は関手です。 $(m n) p = m (n p)$ と $e m = m = m e$ なので、アソシエータとユニタは単位となり、五角形と三角形が成り立ちます。編み込みには射 $m n \to n m$ が必要ですが、これは $m n = n m$ の場合にのみ存在し、それがアイデンティティとなります。したがって、$M$ が可換である場合にまさにブレイディングが存在します。そのすべてのコンポーネントはアイデンティティであるため、ユニークであり、六角形が保持されます。
:::

::: solution exr:mcc-set-pentagon
マップ $f$、$g$、$h$ の場合、$(f \times (g \times h)) \circ \alpha$ と $\alpha \circ ((f \times g) \times h)$ の両方が $((a, b), c)$ を $(f(a), (g(b), h(c)))$ に送信します。 $\beta$ を自然にしましょう。 1 つの要素を持つ 3 つのセットでは 1 つのマップがあるため、$\beta_{1, 1, 1} = \alpha_{1, 1, 1}$ になります。 $a \in A$、$b \in B$、および $c \in C$ の場合、$a, b, c$ は $1$ のマップも表すものとします。自然が与える
$$ \beta_{A, B, C}((a, b), c) = (a \times (b \times c))(\beta_{1, 1, 1}((\ast, \ast), \ast)) = (a, (b, c)) . $$
@eq:mcc-pentagon の両側は $((- \times -) \times -) \times -$ から $- \times (- \times (- \times -))$ への自然な変換であり、同じ引数は 1 つしかないことを示しています。
:::

::: solution exr:mcc-matrix-algebra
行列の乗算は双一次であるため、$\mu$ by @thm:tp-universal、$j = k$ の場合は $\mu(E_{ij} \otimes E_{kl}) = E_{il}$、それ以外の場合は $0$ の線形マップが得られます。ユニットは$\eta(c) = c (E_{11} + E_{22})$です。次に、$\mu(\eta(1) \otimes E_{kl}) = E_{kk} E_{kl} = E_{kl} = \lambda(1 \otimes E_{kl})$、右単位の法則は同じです。
:::

::: solution exr:mcc-cat-ccc
$\theta \colon F \Rightarrow F'$ と $u \colon a \to a'$ には、$\operatorname{ev}(F, a) = F(a)$ と $\operatorname{ev}(\theta, u) = \theta_{a'} \circ F(u) = F'(u) \circ \theta_a$ を入力します。これは、$\theta$ と $u$ の水平方向の合成です。ここで、$u$ は、1 点カテゴリからの関手間の自然な変換として読み取られます。したがって、$\operatorname{ev}$ は @thm:fnt-interchange によってコンポジットを保持します。 $F \colon \mathcal{X} \times \mathcal{A} \to \mathcal{B}$ の場合は $\hat{F}(x) = F(x, -)$ を、$v \colon x \to x'$ の場合は $\hat{F}(v)$ にコンポーネント $F(v, 1_a)$ を持たせます。次に、$\operatorname{ev} \circ (\hat{F} \times 1) = F$、そしてこの方程式はオブジェクトと射に関して $\hat{F}$ を修正します。
:::

::: solution exr:mcc-sign-unique
$V_i \otimes W_j$ では、マップ $\sigma$ は $c^{i j}$ 倍のスワップであり、$c \ne 0$ であるため、これは同型です。射は次数を保つので当然です。同次因子を持つ $(a \otimes b) \otimes c$ の最初の六角形では、左側は因子 $c^{|a| \, |b \otimes c|}$ を与え、右側は $c^{|a| |b|} c^{|a| |c|}$ を与えます。 3 つの奇数ベクトル $|b \otimes c| = 0$ の場合、因数は $1$ と $c^2$ になります。逆に、$c^2 = 1$ の場合、$c^k$ は $k$ モジュロ $2$ のみに依存するため、両方の六角形が成り立ちます。したがって、$c = 1$ はスワップを与え、$c = -1$ は符号ルールを与えます。
:::

::: solution exr:mcc-zero-initial
@eq:mcc-closed、$\mathcal{C}(0 \times X, Y) \cong \mathcal{C}(0, Y^X)$ は要素が 1 つなので、$0 \times X$ が初期値です。 $f \colon X \to 0$にしましょう。続いて$\pi_1 \circ \langle 1_X, f \rangle = 1_X$。オブジェクト $X \times 0 \cong 0 \times X$ は初期値なので、$\langle 1_X, f \rangle \circ \pi_1 = 1_{X \times 0}$ です。したがって、$X$ は初期値であり、$f$ は初期オブジェクト間の射、つまり同型射です。
:::

::: solution exr:mcc-prove-vect-closed
塩基 $e_i$、$f_k$、$g_l$ を考えてみましょう。 $e_i \otimes f_k$ における $h$ の行列 $H$ の列は、$h(e_i \otimes f_k)$ の座標を保持するため、$H$ は $p \times m n$ になります。空間 $\operatorname{Hom}(V, W)$ は行列単位 $E_{lk}$ の基底を持っているため、その次元は $p n$ です。 $E_{lk}$における$\varphi(h)(e_i)$の座標は、$g_l$における$h(e_i \otimes f_k)$の座標となります。したがって、$\varphi(h)$ の行列は $p n \times m$ となり、$\varphi$ は、$H$ の各 $p m n$ エントリを 1 つの場所に移動します。それは全単射です。自然性は、@thm:mcc-vect-closed の証明における計算です。
:::

::: solution exr:mcc-prove-set-ccc
$\operatorname{ev}(\hat{f}(x), a) = \hat{f}(x)(a) = f(x, a)$ なので、@eq:mcc-transpose が成り立ちます。 $g \colon X \to B^A$ が $\operatorname{ev} \circ (g \times 1_A) = f$ を満たす場合、すべての $a$ に対して $g(x)(a) = f(x, a)$、したがって各 $x$ に対して $g(x) = \hat{f}(x)$ になります。
:::

::: solution exr:mcc-prove-presheaf
関手 $y$ と合成により、$G^F$ がプレシーフになります。 $u \colon c' \to c$ の場合、$\theta$ の自然性は $(1_c, s)$ を $(u, F(u) s)$ に送信するため、$G(u)(\theta_c(1_c, s)) = \theta_{c'}(u, F(u) s) = \operatorname{ev}_{c'}(G^F(u)(\theta), F(u) s)$ および $\operatorname{ev}$ は自然です。米田補題 $\widetilde{X(u) x} = \tilde{x} \circ y(u)$ により、$\hat{h}$ は自然になり、$\check{g}$ は合成として自然になります。次に$\check{\hat{h}}_c(x, s) = h_c(\tilde{x}_c(1_c), s) = h_c(x, s)$。逆の順序では、$v \colon d \to c$ では、
$$ \hat{\check{g}}_c(x)_d(v, s) = g_d(X(v) x)_d(1_d, s) = g_c(x)_d(v, s) , $$
$g$ の自然さによって。カテゴリ $0 \to 1$ の場合、プレシーフ $y(1)$ は終端であり、$y(0)(1) = \varnothing$ です。したがって、$G^F(1)$ は自然変換 $F \Rightarrow G$ のセットであり、$G^F(0)$ はマップ $F(0) \to G(0)$ のセットであり、制限により $\theta$ が $\theta_0$ に送信されます。
:::

::: solution exr:mcc-prove-monads
$\theta$ とそれ自体のテンソル積は、$(\theta \ast \theta)_X = T'(\theta_X) \circ \theta_{T(X)}$ (@def:fnt-horizontal) との水平合成です。したがって、条件 $\theta \circ \mu = \mu' \circ (\theta \otimes \theta)$ および $\theta \circ \eta = \eta'$ は、各 $X$ で述べられているとおりになります。準同型 $k \colon M \to N$ の場合は、$\theta_X(m, x) = (k(m), x)$ とします。最初の条件の両側は、$(m, (n, x))$ から $(k(m) k(n), x) = (k(m n), x)$、および $\theta_X(e, x) = (k(e), x) = (e', x)$ を送信します。
:::

::: solution exr:mcc-prove-distributive
付加語、$A + B$ のユニバーサル プロパティ、および付加語を再度使用します。
$$ \mathcal{C}((A + B) \times C, X) \cong \mathcal{C}(A + B, X^C) \cong \mathcal{C}(A, X^C) \times \mathcal{C}(B, X^C) \cong \mathcal{C}(A \times C, X) \times \mathcal{C}(B \times C, X) . $$
最後のセットは$\mathcal{C}((A \times C) + (B \times C), X)$です。 @eq:adj-natural により、$\hat{h} \circ i_1$ の転置は $h \circ (i_1 \times 1_C)$ になります。したがって、コンポジットは $h$ を $h \circ d$ に送信します。ここで、$d$ はステートメントの射です。 $d$ との合成によって与えられる自然な全単射は、@cor:yon-iso の双対によって $d$ を同型写像とします。 $0$ の場合、$\mathcal{C}(0 \times C, X) \cong \mathcal{C}(0, X^C)$ には 1 つの要素があります。
:::

::: solution exr:mcc-coherence
$n$ 変数のワード $W$ について、$N(W)$ を、$P$ の変数数の $W$ の係数 $P \otimes Q$ の合計とします。ステップ $(A \otimes B) \otimes C \to A \otimes (B \otimes C)$ は、$A$ の変数の数だけ $N$ を下げます。右括弧で囲まれた単語 $R$ は最小値 $n - 1$ を持ち、その値を持つ唯一の単語です。したがって、ステップの各パスは、最大 $N(W) - n + 1$ ステップの後、$R$ で終了します。

$N(W)$ で誘導を使用します。 2 つのパスが $s_1 \colon W \to W_1$ および $s_2 \colon W \to W_2$ のステップから始まるようにします。 $s_1$ と $s_2$ が互いに素な要素に作用する場合は、それぞれを順番に適用します。 $\otimes$ は関手であるため、2 つの正方形は交換されます。 1 つのステップが、他のステップが全体として動く因子の内部で作用する場合、$\alpha$ の自然性は 2 乗を与えます。それ以外の場合、2 つのステップは係数 $((A \otimes B) \otimes C) \otimes D$ で重なり、五角形が 2 つのパスを閉じます。いずれの場合も、$V$ という単語があり、$W_1$ および $W_2$ から $V$ までのパスがあり、通勤図を形成します。帰納法により、$W_1$ から $R$ までのすべてのパスが一致し、$W_2$ と $V$ からのすべてのパスも一致します。したがって、指定された 2 つのパスは一致します。

$c_W \colon W \to R$ を共通射とします。各ステップごとに $s \colon W \to W'$、$c_{W'} \circ s = c_W$。したがって、ステップとその逆の合成である形式射 $W \to W'$ は、$c_{W'}^{-1} \circ c_W$ と等しくなります。
:::

::: solution exr:mcc-lambek-scott
変数を単位として、$x : A \vdash t : B$ と $y : B \vdash s : C$ を $s[t / y]$ として置換して構成します。置換は連想的なので、$\mathcal{T}$ はカテゴリです。タイプ $1$ は、タイプ $1$ の各項が $\langle\rangle$ であるという規則により終端となります。製品 $A \times B$ には投影 $\operatorname{fst} x$ および $\operatorname{snd} x$ があり、ペアリングは $\operatorname{fst}$ および $\operatorname{snd}$ のルールによって存在し、$\langle \operatorname{fst} p, \operatorname{snd} p \rangle = p$ によって一意です。評価は$z : (A \to B) \times A \vdash (\operatorname{fst} z) (\operatorname{snd} z) : B$です。 $z : X \times A \vdash t : B$ の転置は $\lambda a. t[\langle x, a \rangle / z]$ です。 $\beta$ ルールは @eq:mcc-transpose を与え、$\eta$ ルールは一意性を与えます。

解釈は@sec:mcc-lambdaの代入規則による関手であり、@prop:mcc-beta-etaによる方程式を尊重します。 $\Phi \colon \mathcal{T} \to \mathcal{C}$ は構造を維持し、基本タイプについては $[-]$ と合意します。すべてのタイプに同意します。各用語は、ペア、射影、アプリケーション、および抽象化によって変数から構築され、@eq:mcc-interpretation は $\pi_i$、$\langle -, - \rangle$、$\operatorname{ev}$ で書き込み、転置します。 $\Phi$ はこれらをすべて保持するため、$t$ の帰納法により $\Phi(t) = [t]$ になります。
:::

::: solution exr:mcc-compute
有理演算は正確であるため、チェックには丸め誤差がありません。 `Assoc` は、@fig:mcc-pentagon と同様に、すべての段階的空間の恒等行列を与えます。クロネッカー積は結合性があるため、自然性の両辺は $a \otimes b \otimes c$ に等しくなります。 `Natural` は、@sec:mcc-opening が予測するように、すべてのランダムな選択に対して true を返します。 `Pentagon` は @sec:mcc-monoidal によって true を返し、@prop:mcc-graded-symmetric によって `Hexagons` を返します。最大で $3$ 要素を含むセットの場合、`AllMaps` は $|Z|^{|X| |Y|}$ マップをリストし、`Curry` はそれらを $(|Z|^{|Y|})^{|X|}$ マップ $X \to Z^Y$ に 1 対 1 で送信します。 $|X| = |Y| = |Z| = 3$ の場合、両方の番号は $3^9 = 19683$ です。
:::

::: solution exr:mcc-lean
付属語の全単射は `homEquiv` です。

```lean
import Mathlib.CategoryTheory.Monoidal.Closed.Basic
open CategoryTheory MonoidalCategory

example {C : Type*} [Category C] [MonoidalCategory C] [MonoidalClosed C] (A X Y : C) :
    (A ⊗ X ⟶ Y) ≃ (X ⟶ (ihom A).obj Y) :=
  (ihom.adjunction A).homEquiv X Y
```

`ihom.adjunction A` のカウントは $A \otimes [A, Y]$ から $Y$ までの `ihom.ev A` です。
:::
