---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fnt-functors
1. グループ $\{\pm 1\}$ はアーベル語であるため、それ自体がアーベル化されています。 $S_3$ の交換子の部分群は $A_3$ であるため、関手は転置の剰余類を $-1$ に送信するマップ $S_3/A_3 \to \{\pm 1\}$ を与えます。同型写像です。
2. マップ $n \mapsto 3n$ は $(\mathbb{Z}, +)$ の準同型なので、アイデンティティ $0$ を $0$ に送信し、複合 $m + n$ を $3m + 3n$ に送信します。それは関手です。マップ $n \mapsto n + 1$ は、アイデンティティ $0$ を $1$ に送信しますが、これはアイデンティティではないため、関手ではありません。
3. 円と 8 の字はパス接続されているため、$\pi_0$ はそれぞれを $1$ 要素を持つセットに送信します。 2 つの互いに素な円には、$2$ パス コンポーネントがあります。 $1$ 要素と $2$ 要素を含むセットは同型ではないため、@prop:fnt-preserves-iso によってスペースは同型ではありません。
:::

::: answer chk:fnt-contravariant
1. $T$ の行列は、行 $(0, -1)$ と $(1, 0)$ を持つ行列です。双対基底の $T'$ の行列はその転置であり、行 $(0, 1)$ と $(-1, 0)$ があります。したがって、$T'$ は、他の方向への直角の回転になります。
2. $f^{-1}(3\mathbb{Z}) = \{n : 2n \in 3\mathbb{Z}\} = 3\mathbb{Z}$。$3$ が $n$ を除算するとき、$3$ は $2n$ を正確に除算するためです。直接画像は$f(3\mathbb{Z}) = 6\mathbb{Z}$です。
3. マップ $h \colon \{0, 1\} \to Y$ は $(h(0), h(1))$ のペアであるため、$\operatorname{Hom}(\{0, 1\}, Y)$ は $Y \times Y$ と全単射になります。マップ $h \mapsto g \circ h$ は $(y_0, y_1) \mapsto (g(y_0), g(y_1))$ になります。
:::

::: answer chk:fnt-full-faithful
1. これは忠実です。同じ基礎となる加法マップを持つ 2 つのリング準同型写像は等しいです。これは完全ではありません。$n \mapsto 2n$ はアーベル群の準同型 $\mathbb{Z} \to \mathbb{Z}$ であり、$1$ を $2$ に送信するため、環準同型ではありません。
2. プレオーダーのカテゴリでは、2 つのオブジェクト間には最大 1 つの射が存在します。最大 1 つの要素を含むセットからのマップは常に単射的です。
3. No. The abelianization of $S_3$ is $S_3/A_3$. $S_3$ の恒等式と $(1\,2)$ による共役は異なる準同型 $S_3 \to S_3$ であり、$g$ の共役は交換子部分群を法とする $g$ と合同であるため、どちらも $S_3/A_3$ の恒等写像を誘導します。
:::

::: answer chk:fnt-actions
1. 両方の関手は 1 つのオブジェクトをセット $G$ に送信します。左乗算の場合、要素 $g$ はマップ $x \mapsto gx$ に移動します。 For conjugation, it goes to the map $x \mapsto g x g^{-1}$.
2. $s \circ s = 1_X$ となるようなマップ $s \colon X \to X$ を含むセット $X$、つまりインボリューションを含むセット。
3. $\{0, 1, 2\} \to \{0, 1, 2, 3, 4, 5\}$ が含まれます。
:::

::: answer chk:fnt-natural
1. The upper path is $\mathcal{P}(f)(\eta_{\{1, 2\}}(1)) = f(\{1\}) = \{a\}$. The lower path is $\eta_{\{a\}}(f(1)) = \{a\}$. The two paths agree.
2. Yes for both. The identity maps give $f \circ 1_X = 1_Y \circ f$.マップ $t_X \colon X \to \{\ast\}$ の場合、定数関手は $f$ を $\{\ast\}$ と $t_Y \circ f = t_X$ の単位に送信します。これは、両方とも 1 つの要素を持つセットにマップされるためです。
3. 行列の行列式は $2 - 1 = 1$ および $f(1) = 1$ です。最初にエントリを減らすと、行列式 $2 \cdot 1 - 1 \cdot 1 = 1$ を使用した $\mathbb{Z}/5$ 上の同じ行列が得られます。どちらのパスでも $1 \in (\mathbb{Z}/5)^{\times}$ が得られます。
:::

::: answer chk:fnt-functor-categories
1. オブジェクトは、@chk:fnt-actions のように、インボリューション $s$ を持つセット $X$ です。 $(X, s)$ から $(Y, t)$ への射は、$a \circ s = t \circ a$ を持つマップ $a \colon X \to Y$ です。
2. まさに、$a_0$ と $a_1$ が両方とも全単射であるとき (@thm:fnt-componentwise-iso による)。
3. $(H\alpha)_X = H(\alpha_X) \colon HF(X) \to HG(X)$。 $f \colon X \to Y$ の場合、$H$ を $\alpha$ の 2 乗に適用します: $HG(f) \circ H(\alpha_X) = H(G(f) \circ \alpha_X) = H(\alpha_Y \circ F(f)) = H(\alpha_Y) \circ HF(f)$。
:::

::: answer chk:fnt-cat
1. 関手 $\mathsf{2} \to \mathsf{2}$ は、@exr:fnt-monotone による $\{0 \le 1\}$ のモノトーン マップです。 $3$: 2 つの定数マップと恒等があります。 $0$と$1$を入れ替えたマップは単調ではありません。 Only the identity is an isomorphism of $\mathsf{Cat}$.
2. $\operatorname{Hom}(f, g)(h) = 1_{\mathbb{N}} \circ h \circ f$, the map $\{0\} \to \mathbb{N}$ with $0 \mapsto h(1) = 6$.
3. はい。マップ $f \colon X \to X'$ と $g \colon Y \to Y'$ のペアは、$f \times g \colon X \times Y \to X' \times Y'$、$(x, y) \mapsto (f(x), g(y))$ になります。マップは各座標に作用するため、法則が成り立ちます。
:::

## 演習

::: solution exr:fnt-forget-faithful
同じ基礎となるマップを持つ 2 つの準同型写像は等しいため、$U$ は忠実です。これは完全ではありません。$0$ と $1$ を交換する $\mathbb{Z}/2$ のマップは、$0$ を修正しないため、準同型写像ではありません。 2 つの異なるグループが同じ基底セットを持つことができます。$\mathbb{Z}/4$ と $\mathbb{Z}/2 \times \mathbb{Z}/2$ は両方ともセット $\{0, 1, 2, 3\}$ に置くことができます。 So $U$ is not injective on objects.
:::

::: solution exr:fnt-monotone
関手 $F \colon P \to Q$ は要素上のマップであり、$x \le y$ に対して射 $F(x) \to F(y)$、つまり $F(x) \le F(y)$ を与えます。なので$F$はモノトーンです。逆に、モノトーンマップは各射 $x \le y$ を 1 つの射 $F(x) \le F(y)$ に送信します。 $Q$ は 2 つのオブジェクト間で射を最大 1 つしか持たないため、法則が成り立ちます。関手は、$F(x) \le F(y)$ が $x \le y$ を意味するときに完全になります。
:::

::: solution exr:fnt-mod-two
準同型 $f \colon A \to B$ は $2a$ を $2f(a)$ に送信するため、$f(2A) \subseteq 2B$、$f$ は $\bar f \colon A/2A \to B/2B$、$a + 2A \mapsto f(a) + 2B$ を誘導します。両方とも $a + 2A$ を $g(f(a)) + 2C$ に送信するため、アイデンティティはアイデンティティと $\overline{g \circ f} = \bar g \circ \bar f$ を誘導します。関手は $\mathbb{Z}$ を $\mathbb{Z}/2$ に送信します。 $\mathbb{Z}/6$、$2A = \{0, 2, 4\}$では、商は$\mathbb{Z}/2$になります。 $\mathbb{Z}/2 \times \mathbb{Z}/4$、$2A = \{0\} \times \{0, 2\}$では、商は$\mathbb{Z}/2 \times \mathbb{Z}/2$になります。
:::

::: solution exr:fnt-identity-constant
恒等関手は、$1_X$ を $1_X$ に送信し、$g \circ f$ を $g \circ f$ に送信します。定数関手は、すべてのオブジェクトを $D$ に送信し、すべての射を $1_D$ に送信します。次に$1_X \mapsto 1_D$、$g \circ f \mapsto 1_D = 1_D \circ 1_D$。 $\operatorname{Hom}(X, Y)$ のすべてが $1_D$ になるため、$\mathcal{C}$ の各 $\operatorname{Hom}(X, Y)$ が最大 1 つの要素を持つ場合、正確に忠実になります。したがって、$\mathcal{C}$が予約注文の場合は正確に忠実です。
:::

::: solution exr:fnt-split-mono
$r \circ m = 1$ の場合、$F(r) \circ F(m) = F(1) = 1$ となるため、$F(m)$ は分割単型性となります。ここで、$F$ を完全かつ忠実なものとし、$F(f) \colon F(X) \to F(Y)$ が逆の $h$ を持つようにします。 $F$がいっぱいなので、$g \colon Y \to X$の一部は$h = F(g)$。次に$F(g \circ f) = h \circ F(f) = 1 = F(1_X)$、そして$F$が忠実なので$g \circ f = 1_X$となります。同じく$f \circ g = 1_Y$。したがって、$f$ は同型写像です。
:::

::: solution exr:fnt-pi0
$x$のパス部分には$[x]$と書きます。 $[x] = [x']$ の場合、$x$ から $x'$ へのパス $p$ があり、$f \circ p$ は $f(x)$ から $f(x')$ へのパスです。したがって、$\pi_0(f)([x]) = [f(x)]$ は明確に定義されています。次に$\pi_0(1_X)[x] = [x]$と$\pi_0(g \circ f)[x] = [g(f(x))] = \pi_0(g)(\pi_0(f)[x])$。

プレーンはパス接続されているため、$\pi_0(\mathbb{R}^2)$ には $1$ 要素があります。 $(a, b) \neq (0, 0)$ の $\ell(x, y) = ax + by + c$ を $L = \{\ell = 0\}$ にします。 2 つの半平面 $\{\ell > 0\}$ と $\{\ell < 0\}$ は凸面なので、パスが接続されています。一方から他方へのパスは、中間値定理に反して、ゼロなしで符号を変える連続関数 $\ell \circ p$ を与えます。したがって、$\pi_0(\mathbb{R}^2 \setminus L)$ には $2$ 要素があり、空間は @prop:fnt-preserves-iso により同相ではありません。
:::

::: solution exr:fnt-discrete
$\mathcal{I}$ の唯一の射は恒等式であり、$1_i$ の二乗は $\alpha_i \circ 1 = 1 \circ \alpha_i$ です。だからどの家族も自然です。この例では、$3^2 = 9$ マップ $\{0, 1\} \to \{0, 1, 2\}$ と $2^1 = 2$ マップ $\{0\} \to \{0, 1\}$ があるため、$9 \cdot 2 = 18$ の自然な変換になります。
:::

::: solution exr:fnt-singleton
$f \colon X \to Y$および$x \in X$、$\mathcal{P}(f)(\eta_X(x)) = f(\{x\}) = \{f(x)\} = \eta_Y(f(x))$の場合。自然な変換 $\mathcal{P} \Rightarrow 1_{\mathsf{Set}}$ には、コンポーネント $\mathcal{P}(\varnothing) \to \varnothing$ が含まれます。ただし、$\mathcal{P}(\varnothing) = \{\varnothing\}$ には要素が 1 つあり、要素が 1 つのセットから空のセットへのマップはありません。したがって、自然かどうかにかかわらず、地図のファミリーさえ存在しません。
:::

::: solution exr:fnt-ab-full
アーベル群間の準同型は、$\mathsf{Ab}$ と $\mathsf{Grp}$ で同じであるため、包含は各オム集合の全単射であり、完全で忠実です。同じ理由で、$\mathsf{CRing} \to \mathsf{Ring}$ も完全かつ忠実です。忘却関手 $\mathsf{Ring} \to \mathsf{Ab}$ は忠実であり、完全ではありません (@chk:fnt-full-faithful による)。
:::

::: solution exr:fnt-count-nats
1. ここでは $G(u)$ が ID であるため、条件は $a_0 = a_1 \circ u$ です。 $4$ マップ $a_1 \colon \{0, 1\} \to \{0, 1\}$ のそれぞれは、正確に 1 つの $a_0$ を提供します。値を順番にリストすると、$a_1 = (0, 1)$ は $a_0 = (0, 0, 1)$ になります。 $a_1 = (1, 0)$ は $a_0 = (1, 1, 0)$ を与えます。 $a_1 = (0, 0)$ は $a_0 = (0, 0, 0)$ を与えます。 $a_1 = (1, 1)$ は $a_0 = (1, 1, 1)$ になります。つまり、$4$があります。
2. 条件は$x = 0, 1, 2$の$u(a_0(x)) = a_1(u(x))$です。したがって、$a_0(x)$ は $u^{-1}(a_1(u(x)))$ 内に存在する必要があり、$u^{-1}(0) = \{0, 1\}$ には $2$ 要素があり、$u^{-1}(1) = \{2\}$ には $1$ が含まれます。 $a_1 = (0, 1)$ の場合: $2 \cdot 2 \cdot 1 = 4$ の選択肢は $a_0$ です。 $a_1 = (0, 0)$の場合：$2 \cdot 2 \cdot 2 = 8$。 $a_1 = (1, 1)$の場合：$1$。 $a_1 = (1, 0)$の場合：$1 \cdot 1 \cdot 2 = 2$。合計は$4 + 8 + 1 + 2 = 15$です。
3. パッケージのテスト `TestSetNats` は、両方の関手を `SetFunctor` 型の値として構築し、`SetNats(F, F)` が $15$ であり、`SetNats(F, G)` が $4$ であることを確認します。
:::

::: solution exr:fnt-lean-iso
左側を 1 つの合成のイメージとして書き換え、合成をキャンセルし、関手の恒等則を使用します。

```lean
import Mathlib.CategoryTheory.Iso
open CategoryTheory

example {C D : Type*} [Category C] [Category D] (F : C ⥤ D) {X Y : C} (f : X ⟶ Y) [IsIso f] :
    F.map f ≫ F.map (inv f) = 𝟙 (F.obj X) := by
  rw [← F.map_comp, IsIso.hom_inv_id, F.map_id]

example {C D : Type*} [Category C] [Category D] (F : C ⥤ D) {X Y : C} (f : X ⟶ Y) [IsIso f] :
    F.map (inv f) ≫ F.map f = 𝟙 (F.obj Y) := by
  rw [← F.map_comp, IsIso.inv_hom_id, F.map_id]
```

この本の表記では、最初のステートメントは $F(f^{-1}) \circ F(f) = 1_{F(X)}$ です。 2 つのステートメントを合わせると、$F(f^{-1})$ は $F(f)$ の逆、つまり @prop:fnt-preserves-iso であることがわかります。
:::

::: solution exr:fnt-no-dual-fields
多項式 $x^2 - 1$ は、$K$ に最大で $2$ 根 $1$ および $-1$ を持ちます。したがって、$K$ の最大 $3$ 要素は $0$ であるか、正方形の $1$ を持ち、$3$ を超える要素を持つフィールドには、$c \neq 0$ および $c^2 \neq 1$ を含む要素 $c$ があります。同型写像である $V = W = K$ と $T(x) = cx$ を考えてみましょう。次に、$T'(\psi) = c\psi$、自然性は $\theta_V(v) = T'(\theta_V(Tv)) = c^2 \theta_V(v)$ になります。したがって、$(c^2 - 1)\theta_V(v) = 0$、および $\theta_V = 0$ は矛盾しています。 $K$ のサイズは、$c$ を見つけるために使用されます。 $\mathbb{F}_2$ および $\mathbb{F}_3$ では、ゼロ以外のすべての $c$ には $c^2 = 1$ があり、この引数は失敗します。
:::

::: solution exr:fnt-mono-components
$\beta, \gamma \colon H \Rightarrow F$を$\alpha \circ \beta = \alpha \circ \gamma$にしましょう。垂直構成はコンポーネントで計算されるため、各 $X$ に対して $\alpha_X \circ \beta_X = \alpha_X \circ \gamma_X$ になります。 $\alpha_X$ は単型なので、$\beta_X = \gamma_X$、つまり $\beta = \gamma$。二重に、各 $\alpha_X$ がエピモーフィズムである場合、$\beta \circ \alpha = \gamma \circ \alpha$ は $\beta_X \circ \alpha_X = \gamma_X \circ \alpha_X$ を与え、したがって $\beta_X = \gamma_X$ となり、$\alpha$ は $[\mathcal{C}, \mathcal{D}]$ のエピモーフィズムになります。
:::

::: solution exr:fnt-whiskering
1. $(K\alpha \circ \beta F)_X = K(\alpha_X) \circ \beta_{F(X)} = (\beta \ast \alpha)_X$。 $\mathcal{D}$ の射 $\alpha_X \colon F(X) \to G(X)$ に対する $\beta$ の自然性平方は $K(\alpha_X) \circ \beta_{F(X)} = \beta_{G(X)} \circ H(\alpha_X)$ となり、つまり $(\beta G \circ H\alpha)_X$ になります。
2. $K\alpha$ は @chk:fnt-functor-categories によって自然です。 $\beta F$ は、$f$ の 2 乗が $F(f)$ の $\beta$ の 2 乗であるため、自然です。自然な変換の垂直合成は自然なので、$\beta \ast \alpha$ は自然です。
3. @thm:fnt-interchangeの表記を使用します。パート 1 により、$K(\beta_X \circ \alpha_X) = K(\beta_X) \circ K(\alpha_X)$ 以降、左側は $K\beta \circ K\alpha \circ \delta F \circ \gamma F$ になります。もう一度その1で、右側は$(K\beta \circ \delta G) \circ (J\alpha \circ \gamma F)$です。 $\delta$ と $\alpha$ のパート 1 は、両方とも $\delta \ast \alpha$ であるため、$K\alpha \circ \delta F = \delta G \circ J\alpha$ になります。したがって、双方は同意します。
:::

::: solution exr:fnt-transpose-inverse
1. 行 $(a, b)$ および $(c, d)$、$\det A = ad - bc$ を持つ $A$ の場合。環準同型 $f$ は $f(ad - bc) = f(a) f(d) - f(b) f(c) = \det f(A)$ を与えます。
2. $\sigma_R(A) = (A^{\mathsf T})^{-1}$と書きます。すると、$\sigma_R(AB) = (B^{\mathsf T} A^{\mathsf T})^{-1} = (A^{\mathsf T})^{-1} (B^{\mathsf T})^{-1} = \sigma_R(A) \sigma_R(B)$なので、$\sigma_R$は準同型、$\sigma_R \circ \sigma_R$は恒等なので同型です。エントリに適用されたリング準同型 $f$ は転置と可換であり、$f(A) f(A^{-1}) = f(A A^{-1}) = 1$ は逆と可換です。つまり、$f(\sigma_R(A)) = \sigma_S(f(A))$、これは自然です。
3. $A$ に $(1, 1)$ と $(0, 1)$ の行、そして $B$ の行 $(1, 0)$ と $(1, 1)$ を持たせ、$n > 2$ のとき単位行列で完成させます。次に、$AB$ には $(2, 1)$ と $(1, 1)$ の行があり、$BA$ には $(1, 1)$ と $(1, 2)$ の行があります。 $1 \neq 0$から$R$、$AB \neq BA$、さらに$A^{\mathsf T} B^{\mathsf T} = (BA)^{\mathsf T} \neq (AB)^{\mathsf T}$。したがって、$A \mapsto A^{\mathsf T}$は製品を尊重しません。
:::

::: solution exr:fnt-identity-nats
1. 各 $a \mapsto na$ はアーベル群の準同型であり、すべての準同型 $f$ に対する $f(na) = n f(a)$ です。
2. $n = \alpha_{\mathbb{Z}}(1)$ にしましょう。 $a \in A$ の場合、$h_a \colon \mathbb{Z} \to A$ を $h_a(1) = a$ との準同型射とします。 $h_a$ の自然性は $\alpha_A(a) = \alpha_A(h_a(1)) = h_a(\alpha_{\mathbb{Z}}(1)) = h_a(n) = na$ になります。
3. 同じ引数を $h_g \colon \mathbb{Z} \to G$、$1 \mapsto g$ とすると、$\alpha_G(g) = g^n$ が得られます。 $n \ge 2$ の場合、$(ab)^n = ab\,ab \cdots ab$ および $a^n b^n$ は、$a$ および $b$ のフリー グループの異なる短縮ワードです。 $n \le -1$ の場合、縮小ワード $(ab)^n = (b^{-1} a^{-1})^{-n}$ は $b^{-1}$ で始まり、$a^n b^n$ は $a^{-1}$ で始まります。したがって、$n = 0$ と $n = 1$ のみがすべてのグループの準同型を与え、両方とも自然な変換を与えます。 $S_3$ では、すべての要素の順序は $1$、$2$、または $3$ であるため、$g^n$ は $n$ のモジュロ $6$ にのみ依存します。このマップは、まさに $n \equiv 0$ および $n \equiv 1$ を $6$ で割った $S_3$ の準同型写像です。たとえば、$n = 2$ の場合、次数 $3$ の $st$ と $s$、$t$ の 2 つの転置により、$(st)^2 \neq 1 = s^2 t^2$ が得られます。
:::

::: solution exr:fnt-character-dual
1. 準同型 $\varphi \colon A \to B$ は $\widehat{\varphi} \colon \widehat{B} \to \widehat{A}$、$\chi \mapsto \chi \circ \varphi$ を与えます。これは点ごとの和の準同型であり、$\widehat{1_A}$ が恒等式であり、双対空間の場合は $\widehat{\psi \circ \varphi} = \widehat{\varphi} \circ \widehat{\psi}$ です。グループ $\widehat{A}$ は有限です。文字はジェネレータの有限セットの値によって固定され、各値は有限グループ $\frac{1}{|A|}\mathbb{Z}/\mathbb{Z}$ にあります。
2. $\kappa_A(a)(\chi) = \chi(a)$と書きます。各 $\kappa_A$ は準同型です。 $\varphi \colon A \to B$ の場合、ダブルハットは $\Phi$ を $\Phi \circ \widehat{\varphi}$ に送信し、$\kappa_A(a) \circ \widehat{\varphi}$ は $\chi$ を $\chi(\varphi(a)) = \kappa_B(\varphi(a))(\chi)$ に送信します。これは自然なことです。 $A = \mathbb{Z}/n$ の場合、文字は $\chi(1)$ によって固定されます。これは $\frac{1}{n}\mathbb{Z}/\mathbb{Z}$ の任意の要素にすることができるため、$\widehat{A} \cong \mathbb{Z}/n$ になります。 A3、第 8 章によると、有限アーベル群は循環群の積であり、有限積のハットはハットの積です。つまり、$|\widehat{A}| = |A|$、および$|\widehat{\widehat{A}}| = |A|$です。 $a \neq 0$ の場合、$a$ の座標がゼロ以外の循環因子の文字は、$\chi(a) \neq 0$ で $\chi$ になります。したがって、$\kappa_A$ は単射的であり、全単射的です。
3. $\theta_A \colon A \to \widehat{A}$ がすべての同型写像 $\varphi$ に対する $\widehat{\varphi} \circ \theta_B \circ \varphi = \theta_A$ との同型であるとします。 $A = B = \mathbb{Z}/5$ と $\varphi(x) = 2x$ を考えてみましょう。次に$\widehat{\varphi}(\chi) = 2\chi$、$\theta_A(x) = 2\,\theta_A(2x) = 4\,\theta_A(x)$。つまり$3\,\theta_A(x) = 0$。 $\widehat{\mathbb{Z}/5}$ のすべての要素には $1$ または $5$ の順序があるため、$\theta_A(x) = 0$ となり、矛盾します。
:::

::: solution exr:fnt-center-category
1. 恒等変換は中心にあり、2 つの要素の垂直合成は 1 つであるため、中心はモノイドです。 $\alpha$と$\beta$を中心にして、$1_{\mathcal{C}}$の恒等変換を$1$と書きます。 @def:fnt-horizontal のコンポーネントは $\alpha \ast 1 = \alpha = 1 \ast \alpha$ になります。次に、@thm:fnt-interchange 内のすべての関手を $1_{\mathcal{C}}$ に等しいものとします。次に$\alpha \circ \beta = (\alpha \circ 1) \ast (1 \circ \beta) = (\alpha \ast 1) \circ (1 \ast \beta) = \alpha \ast \beta$、同様に$\beta \circ \alpha = (1 \circ \alpha) \ast (\beta \circ 1) = (1 \ast \beta) \circ (\alpha \ast 1) = \alpha \ast \beta$。ということで$\alpha \circ \beta = \beta \circ \alpha$。
2. $\mathsf{B}G$ のアイデンティティからそれ自体への自然な変換は、@ex:fnt-horizontal による、すべての $g \in G$ に対する $g c = c g$ を持つ 1 つの要素 $c$ です。これらは$G$の中心となる要素であり、その複合体が製品となります。
3. $r \in R$ の場合、$R$ は可換であり、すべての $R$ 線形マップと可換であるため、$r$ による乗算は各モジュールで $R$ 線形です。それで中心にあります。逆に、$\alpha$を中央にして$r = \alpha_R(1)$とします。 $m \in M$ の場合、マップ $h_m \colon R \to M$、$s \mapsto sm$ は $R$ 線形であり、自然性により $\alpha_M(m) = h_m(\alpha_R(1)) = rm$ が与えられます。 $r$ が異なると、$R$ に異なるマップが表示されます。つまり中心は$R$で全単射になっています。
:::
