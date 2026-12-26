---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:yon-cayley
1. $\lambda_1$ は $h$ を $1 + h$ に送信するため、サイクル $(0\,1\,2\,3)$ になります。
2. 正しい乗算 $\rho_s \colon h \mapsto h s$。 $g (h s) = (g h) s$ 以降、各 $\lambda_g$ と互換性があります。 $\rho_s = \lambda_g$ の場合は $g = \lambda_g(1) = \rho_s(1) = s$ になりますが、$s$ と $t$ は交換できないため、$\rho_s(t) = t s$ と $\lambda_s(t) = s t$ は異なります。
3. $\mathord{\downarrow} 6 = \{1, 2, 3, 6\}$。ダウンセットされた $\{1, 2, 3\}$ には最大の要素がないため、どの $x$ に対しても $\mathord{\downarrow} x$ ではありません。
:::

::: answer chk:yon-representable
1. $A = \{0, 1\} \times \{0, 1\}$ にしましょう。 $\chi \colon X \to A$ を $(\chi^{-1}(\{1\} \times \{0, 1\}), \chi^{-1}(\{0, 1\} \times \{1\}))$ ペアに送信します。 $A$ へのマップは $\{0, 1\}$ へのマップのペアであり、これらのそれぞれは @prop:yon-power-set によるサブセットであるため、これは全単射です。これは、証明 $(\chi \circ f)^{-1}(B) = f^{-1}(\chi^{-1}(B))$ と同じ理由で自然です。
2. $\operatorname{Hom}(1, 0)$ が空であるため、$\operatorname{Hom}(-, 0)$ には 1 つの頂点 $1_0$ があり、エッジはありません。 $\operatorname{Hom}(-, 1)$ には、$1_1 \circ u = u$ から $1_1 \circ v = v$ までの 2 つの頂点 $u$ および $v$ と 1 つのエッジ $1_1$ があります。
3. $\{0, 1\}$ のサブセット $1_{\{0, 1\}}^{-1}(1) = \{1\}$、および $S$ のオープンセット $\{1\}$。
:::

::: answer chk:yon-lemma
1. $\alpha^S_{\{a, b\}}(f) = \mathcal{P}(f)(S) = f^{-1}(\{1, 2\}) = \{a\}$。
2. $F$ の各エッジに 1 つずつ、$|F(1)| = 2$ として 2 つ。 $\operatorname{Hom}(-, 1)$ のエッジはループの 1 つに進み、両方の頂点は 1 つの頂点に進みます。
3. 忘却関手 $U$ は、$\mathbb{Z}[x]$、A4、@prop:pring-universal で表されます。したがって、変換 $U \Rightarrow U$ は $U(\mathbb{Z}[x]) = \mathbb{Z}[x]$ の要素と一致します。多項式 $p$ は、各リングで変換 $r \mapsto p(r)$ を与えます。数え切れないほどたくさんあります。
:::

::: answer chk:yon-embedding
1. $\mathsf{y}(1)(0) = \{0 \to 1\}$、$\mathsf{y}(1)(1) = \{1_1\}$、$\mathsf{y}(1)(2) = \varnothing$。 $0 \le 1$ のマップは $1_1$ を $0 \to 1$ に送信し、$1 \le 2$ および $0 \le 2$ のマップは空のマップです。
2. $\mathsf{y}(1) = \lambda_1$ は $h$ を $1 + h$ に送信するため、$0 \mapsto 1 \mapsto 2 \mapsto 0$ になります。 $1 + (h + g) = (1 + h) + g$ 以降、正しい乗算ごとに交換されます。
3. 写像 $m \mapsto \lambda_m$ は、$\lambda_m(h) = m h$ とともにモノイドの準同型写像であり、$\lambda_m(1) = m$ 以来単射的です。そのイメージはマップ $M \to M$ のモノイドです。これらのマップは全単射である必要はありません。モノイド $(\mathbb{Z}, \cdot)$ では、マップ $\lambda_0$ はすべての要素を $0$ に送信します。
:::

::: answer chk:yon-universal
1. 関手 $S \mapsto \operatorname{Hom}(R, S) \times S \times S$ とユニバーサル要素 $(R[x, y], (\iota, x, y))$。
2. はい: 各サブセット $T \subseteq Y$ は、ちょうど 1 つのマップ $f \colon Y \to \{0, 1\}$、つまり $T$ 上に $f = 0$ があり、$T$ 上に $f = 1$ があるマップの $f^{-1}(\{0\})$ です。同型 $h$ には $h^{-1}(\{1\}) = \{0\}$ があるため、$h$ は $0$ と $1$ を入れ替えたマップになります。
3. $\mathsf{Set}$ 上のプレシーフ $Z \mapsto \operatorname{Hom}(Z, X) \times \operatorname{Hom}(Z, Y)$ のユニバーサル要素 $(X \times Y, (p_1, p_2))$。マップ $Z \to X \times Y$ は、その 2 つの座標によって決定されます。
:::

::: answer chk:yon-elements
1. エッジ $(1, 1_1)$。頂点 $(0, u)$ からは、それに対する射が 1 つだけ $u$ になり、$(0, v)$ からは射が 1 つだけ、$v$ になります。それ自体からはアイデンティティだけが存在します。
2. 各オブジェクト $(G, g)$ には、$f(1) = g$ との準同型 $f \colon \mathbb{Z} \to G$、つまり $f(n) = g^n$ が 1 つだけ存在します。
3. それ自体で動作する $\mathbb{Z}/4$ の場合、4 つのオブジェクトはすべて終端です。 $\{0, 1\}$ のアクションの場合、なし: 各ポイントのスタビライザーは $\{0, 2\}$ であるため、各 $y$ は 2 つの要素 $g$ に対して $x \cdot g$ になります。
:::

::: answer chk:yon-compute
1. 5: $(0, u)$、$(0, v)$、$(1, 1_1)$ の 3 つの恒等式、および $u$ と $v$ から $(1, 1_1)$ への射。
2. すべてのマップ $F(0) \to F(0)$ とすべてのマップ $F(1) \to F(1)$、つまり $m^m \cdot n^n$ ファミリを試行します。
:::

## 演習

::: solution exr:yon-abelian
準同型 $f \colon \mathbb{Z} \to A$ は、$f(n) = n f(1)$ より $f(1)$ によって決定され、各 $a \in A$ は準同型 $n \mapsto n a$ を与えます。したがって、$f \mapsto f(1)$ は全単射 $\operatorname{Hom}(\mathbb{Z}, A) \to A$ です。それは当然です。$\varphi \colon A \to B$ の場合、マップ $\varphi \circ f$ は $\varphi(f(1))$ になります。したがって、$(\mathbb{Z}, 1)$ は普遍的な要素です。 $(\mathbb{Z}, -1)$ も同様です。各 $a$ は、正確に 1 つの $f$、つまり $f(n) = -n a$ に対して $f(-1)$ になります。
:::

::: solution exr:yon-products-of-sets
$1 = \{\ast\}$ にしましょう。写像 $f \colon 1 \to X$ は $f(\ast)$ によって決定され、$g \circ f$ は $g(f(\ast))$ に進みます。したがって、$(1, \ast)$ は恒等関手の普遍要素です。 $2 = \{0, 1\}$にしましょう。マップ $f \colon 2 \to X$ は $(f(0), f(1))$ のペアによって決定され、$g \circ f$ は $(g(f(0)), g(f(1))) = (g \times g)(f(0), f(1))$ になります。したがって、$(2, (0, 1))$ は $X \mapsto X \times X$ の汎用要素です。
:::

::: solution exr:yon-empty-presheaf
$E$ は表現できません。各セット $A$ について、ホムセット $\operatorname{Hom}(\varnothing, A)$ には空のマップという 1 つの要素がありますが、$E(\varnothing)$ は空です。プレシーフ $F$ は、1 つの要素を持つセット $1$ によって表されます。$\operatorname{Hom}(X, 1)$ には、各 $X$ に対して 1 つの要素があり、すべてのマップ $\{0\} \to \{0\}$ が恒等であるため、全単射は自然です。ユニバーサル要素は $(1, 0)$ です。
:::

::: solution exr:yon-down-set-representable
@def:yon-universal-element により、$(x, \ast)$ は、$D(y) \ne \varnothing$ を含む各 $y$ に対して射 $y \to x$ が 1 つだけ存在し、$D(y) = \varnothing$ の場合は存在しない場合、$D$ のユニバーサル要素です。ポセットには射 $y \to x$ が最大 1 つあるため、条件は次のようになります: $y \le x$ のときはちょうど $y \in D$ になります。つまり、$x \in D$、$D = \mathord{\downarrow} x$、$x$が$D$の最大の要素となります。逆に、$x$ がダウンセット $D$ の最大の要素である場合、$D = \mathord{\downarrow} x$ および $(x, \ast)$ はユニバーサルです。この場合、@prop:yon-universal により、$D$ が正確に表現可能です。
:::

::: solution exr:yon-power-units
@prop:yon-ring-units により、$U$ は $A = \mathbb{Z}[x, x^{-1}]$ で表され、ユニバーサル要素 $x$ が付けられます。 @cor:yon-covariant により、変換 $U \Rightarrow U$ は $A$ の単位と一致し、単位 $w$ は $u$ を $\varphi_u(w)$ に送信する変換を与えます。ここで、$\varphi_u \colon A \to R$ は $\varphi_u(x) = u$ との準同型です。

$A$の単位は$\pm x^n$と$n \in \mathbb{Z}$です。 $g \in \mathbb{Z}[x]$、$g(0) \ne 0$で単位を$f = x^a g$と書き、その逆も同様に$x^b k$と書きます。次に、$\mathbb{Z}[x]$ の $g k = x^{-a-b}$、$g(0) k(0) \ne 0$、つまり $a + b = 0$ と $g k = 1$。 $\mathbb{Z}[x]$の単位は$\pm 1$なので$f = \pm x^a$となります。

したがって、変換は $n \in \mathbb{Z}$ の $u \mapsto u^n$ および $u \mapsto -u^n$ です。最初のものは、環が可換であるため、各環における群の準同型です。 2 番目のものはそうではありません。$\mathbb{Q}$ で、$1$ を $-1$ に送信します。
:::

::: solution exr:yon-idempotents
$A = \mathbb{Z}[x]/(x^2 - x)$ にしましょう。 A4では、@prop:pring-universal、$x$の画像$e$により準同型$\mathbb{Z}[x] \to R$が決まり、$e$ごとに発生します。 A4 の @prop:rquo-universal では、$x^2 - x$ を $0$ に送信するとき、つまり $e^2 = e$ のときに、$A$ を因数分解します。したがって、$\varphi \mapsto \varphi(x)$ は、$\operatorname{Hom}(A, R)$ から $R$ の冪等への全単射です。 @prop:yon-ring-unitsの証明のように、$\psi \circ \varphi$が$\psi(\varphi(x))$になるのですから当然です。

$a + (b - a) x$ は $(a, b)$ になるため、準同型 $\mathbb{Z}[x] \to \mathbb{Z} \times \mathbb{Z}$、$p \mapsto (p(0), p(1))$ がオンになります。そのカーネルは理想的な $(x^2 - x)$ です。$p$ をモニック多項式 $x^2 - x$ で割ると、$p = (x^2 - x) q + c + d x$ が得られます。次に、$p(0) = c$ と $p(1) = c + d$ なので、両方とも $c = d = 0$ のときに正確に消えます。最初の同型定理は $A \cong \mathbb{Z} \times \mathbb{Z}$ を与えます。
:::

::: solution exr:yon-equivalence-relations
1. $\sim$ が $X$ 上の同値関係である場合、$f(y) \sim f(y')$ は $y$ および $y'$ において帰納的、対称的、推移的であるため、$Q(f)(\sim)$ は $Y$ 上の同値関係になります。アイデンティティ マップの場合は、$Q(1_X)(\sim) = {\sim}$。 $g \colon Z \to Y$ の場合、$Q(f \circ g)(\sim)$ と $Q(g)(Q(f)(\sim))$ は両方とも、$f(g(z)) \sim f(g(z'))$ のときに $z$ と $z'$ を正確に関連付けます。
2. $Q \cong \operatorname{Hom}(-, A)$ と仮定します。要素が 1 つある集合には同値関係が 1 つあり、$\operatorname{Hom}(\{0\}, A)$ には $|A|$ 要素があるため、$|A| = 1$ になります。すると、$\operatorname{Hom}(\{0, 1\}, A)$ には 1 つの要素がありますが、$\{0, 1\}$ には 2 つの同値関係があります。これは矛盾です。
:::

::: solution exr:yon-down-set-meets
1. 各 $z$ について、最大下限の定義により、ステートメント $z \le x \wedge y$ は $z \le x$ および $z \le y$ と同じです。つまり、$z \in \mathord{\downarrow} x \cap \mathord{\downarrow} y$ のときはちょうど $z \in \mathord{\downarrow} (x \wedge y)$ になります。
2. $\mathord{\downarrow} 4 \cup \mathord{\downarrow} 6 = \{1, 2, 4\} \cup \{1, 2, 3, 6\} = \{1, 2, 3, 4, 6\}$ および $\mathord{\downarrow} 12$ はすべて 6 つの約数です。 $4$ と $6$ の最小上限は $12$ であり、和集合は $12$ を欠落します。
:::

::: solution exr:yon-closed-sets
連続マップ $\chi \colon X \to S$ を $\chi^{-1}(0)$ に送信します。これは、開いている $\chi^{-1}(1)$ を補完するものであるため、閉じられています。閉集合 $Z$ は、ちょうど 1 つの連続 $\chi$、つまり @prop:yon-sierpinski と $U = X \setminus Z$ のマップ $\chi_U$ の $\chi^{-1}(0)$ です。 $(\chi \circ f)^{-1}(0) = f^{-1}(\chi^{-1}(0))$ なので、全単射は自然です。ユニバーサル要素は $(S, \{0\})$、つまり閉点です。

マップ $U \mapsto X \setminus U$ は、開集合から閉集合への全単射であり、$f \colon Y \to X$ の $f^{-1}(X \setminus U) = Y \setminus f^{-1}(U)$ 以来、自然な同型写像を形成します。
:::

::: solution exr:yon-covariant-power-set
画像の画像はコンポジット下の画像、$g(f(S)) = (g \circ f)(S)$、$1_X(S) = S$なので、$\mathcal{P}_\ast$が関手になります。 $\mathcal{P}_\ast \cong \operatorname{Hom}(A, -)$ と仮定します。セット $\mathcal{P}_\ast(\varnothing) = \{\varnothing\}$ には 1 つの要素があるため、$\operatorname{Hom}(A, \varnothing)$ には 1 つの要素があり、次に $A = \varnothing$ があります。ただし、$\operatorname{Hom}(\varnothing, \{0\})$ には要素が 1 つあり、$\mathcal{P}_\ast(\{0\})$ には要素が 2 つあります。これは矛盾です。
:::

::: solution exr:yon-covariant-direct
$\theta(\alpha) = \alpha_X(1_X)$ にしましょう。 $x \in G(X)$ の場合は、$f \colon X \to Y$ を $\alpha^x_Y(f) = G(f)(x)$ にします。これは当然のことです。$g \colon Y \to Z$、$\alpha^x_Z(g \circ f) = G(g \circ f)(x) = G(g)(G(f)(x)) = G(g)(\alpha^x_Y(f))$ の場合です。続いて$\theta(\alpha^x) = G(1_X)(x) = x$。逆に、$\alpha$ を自然とし、$f \colon X \to Y$ とします。 $f$ の自然性二乗を $1_X$ に適用すると、$\alpha_Y(f \circ 1_X) = G(f)(\alpha_X(1_X))$ が得られるため、$\alpha = \alpha^{\theta(\alpha)}$ になります。したがって、$\theta$ と $x \mapsto \alpha^x$ は逆全単射です。
:::

::: solution exr:yon-truth-values
1. $D$ を $x$ と $F(x) \ne \varnothing$ のセットとします。 $y \le x$ と $F(x) \ne \varnothing$ の場合、$F$ はマップ $F(x) \to F(y)$ を与えるので、$F(y) \ne \varnothing$ になります。したがって、$D$ はダウンセットです。 $D$ 上の $\{\ast\}$ を含む $D$ のプレシーフは、1 つの要素を持つセット間のマップが全単射であり、それらのすべての正方形が可換であるため、$F$ と同型です。
2. 変換には、各 $x$ にマップ $F(x) \to G(x)$ が必要です。このようなマップは、$F(x) = \varnothing$ または $G(x) \ne \varnothing$ のときに正確に存在し、$G(x)$ には最大 1 つの要素しかないため、一意になります。同じ理由で、すべての広場が行き来します。したがって、$D_F \subseteq D_G$ の場合は変換が 1 つあり、それ以外の場合は変換がありません。
3. 各 $\mathsf{y}(x)$ には各セットに最大 1 つの要素があり、そのダウンセットは $\mathord{\downarrow} x$ です。 @thm:yon-embedding により、$\operatorname{Hom}(x, x')$ は変換 $\mathsf{y}(x) \Rightarrow \mathsf{y}(x')$ で全単射になります。パート 2 では、$x \le x'$ のときは一方の側が空ではなく、$\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ のときはもう一方の側が空ではありません。
:::

::: solution exr:yon-frac-direct
$j \colon R \to \operatorname{Frac} R$ を $a \mapsto a/1$ とします。 $K$ のプロパティを $j$ に適用すると、$\Phi \circ \iota = j$ で $\Phi \colon K \to \operatorname{Frac} R$ が得られます。 A4、@thm:idom-universalを$\iota$に適用すると、$\Psi \circ j = \iota$で$\Psi \colon \operatorname{Frac} R \to K$になります。次に$\Phi \circ \Psi \circ j = j$。 $\operatorname{Frac} R$ の固有性もこれを満たしているため、A4 での一意性 @thm:idom-universal により、$\Phi \circ \Psi = 1$ が得られます。同様に $\Psi \circ \Phi \circ \iota = \iota$ と、$K$ のプロパティの一意性により $\Psi \circ \Phi = 1$ が得られます。したがって、$\Phi$ は、$\iota(a)$ を $a/1$ に送信する同型写像です。このような同型写像は $\Phi \circ \iota = j$ を満たすため、一意です。

@thm:yon-unique の証明では、複合 $\Phi \circ \Psi$ と $\Psi \circ \Phi$ は $\gamma = (\alpha^b)^{-1} \circ \alpha^a$ とその逆に隠されており、一意性ステップは $\alpha^b_A$ と @cor:yon-iso の単射です。
:::

::: solution exr:yon-abelian-elements
1. オブジェクトは、アーベル群と要素のペア $(A, a)$ です。射 $(A, a) \to (B, b)$ は $f(a) = b$ との準同型射 $f$ であり、合成は準同型の合成です。
2. @thm:yon-elements では、初期オブジェクトはユニバーサル要素です。各 $(B, b)$ に $f(a) = b$ を持つ $f$ が 1 つだけある場合、$(A, a)$ は 1 つになります。 $(\mathbb{Z}, 1)$ に適用すると、@thm:yon-unique と @exr:yon-abelian によって、$a$ を $1$ に送信する同型写像 $A \to \mathbb{Z}$ が得られます。したがって、初期オブジェクトは無限循環群とジェネレーターのペアであり、その中には $(\mathbb{Z}, 1)$ と $(\mathbb{Z}, -1)$ があります。それらの 2 つの間には、1 つの生成器をもう 1 つの生成器に送信する準同型が 1 つだけ存在します。
3. $(T, t)$ を端末とします。 $(0, 0)$ からの射は 1 つだけあるので、$t = 0$ になります。射 $(\mathbb{Z}, 0) \to (T, 0)$ はすべて準同型 $\mathbb{Z} \to T$ で、数は $|T|$ なので、$|T| = 1$ になります。逆に、1 つの要素 $t$ を持つグループには、各オブジェクトからの射が 1 つだけあります。したがって、終端オブジェクトは 1 つの要素を持つ自明なグループです。
:::

::: solution exr:yon-ext
1. マップ $q$ があり、そのカーネルは $i(\mathbb{Z}/p)$ で、これには $p$ 要素があるため、$|E| = p \cdot p$ になります。 A3により、@thm:fab-structure、$E$は$\mathbb{Z}/p^2$または$\mathbb{Z}/p \times \mathbb{Z}/p$になります。
2. $E = \mathbb{Z}/p \times \mathbb{Z}/p$ にしましょう。 $e_1 = i(1)$ を入れ、$q(e_2) = 1$ で $e_2$ を選択します。次に、$e_1$ および $e_2$ は、$\mathbb{F}_p$ 上の $E$ の基礎であり、それらを $(1, 0)$ および $(0, 1)$ に送信する線形マップは、$i(x) = (x, 0)$ および $q(x, y) = y$ による拡張と同等です。したがって、これらの拡張機能は 1 つのクラスを形成します。

$E = \mathbb{Z}/p^2$ にしましょう。次数 $p$ の要素は、$c p$ と $c \not\equiv 0$ の倍数であるため、$i(1) = a p$ と $a \in (\mathbb{Z}/p)^{\times}$ になります。マップ $q$ は、必要に応じて、$\mathbb{Z}/p$ に $b \ne 0$ を含む $q(1) = b$ であり、そのカーネルは $p \mathbb{Z}/p^2$ です。 $\mathbb{Z}/p^2$のユニット$u$に対する同型$E \to E$は$x \mapsto u x$である。まさに、$a' = u a$ および $b = u b'$ を $p$ で割ったときの、$(a, b)$ から $(a', b')$ と等価です。したがって、$(\mathbb{Z}/p)^{\times}$ の製品 $a b$ は変更されず、同じ製品の 2 つのペアは $u \equiv a'/a$ と同等になります。これにより、$p - 1$ クラスが得られます。異なるグループ $E$ を持つ拡張子は同等ではありません。したがって、$1 + (p - 1) = p$ クラスがあります。
:::

::: solution exr:yon-enriched
1. $M = F(\ast)$ と $m \cdot a = F(a)(m)$ とします。プレシーフは複合材料を反転するため、$(m \cdot a) \cdot b = F(b)(F(a)(m)) = F(a b)(m) = m \cdot (a b)$ および $m \cdot 1 = m$ になります。各 $F(a)$ は線形であり、$F$ は $a$ 内で線形であるため、アクションはバイリニアです。これは正しい $A$ モジュールです。 $\operatorname{Hom}(-, \ast)$ では、$a$ のマップは $h$ を $h \circ a = h a$ に送信します。これは正しい乗算です。
2. 加群準同型の和とスカラー倍は加群準同型なのでベクトル空間を形成し、$\varphi \mapsto \varphi(1)$ は線形です。モジュール準同型は $\varphi(a) = \varphi(1 \cdot a) = \varphi(1) \cdot a$ なので、$\varphi(1)$ で決まります。各 $m$ は、$m \cdot (a b) = (m \cdot a) \cdot b$ 以降のアクションを尊重する準同型 $a \mapsto m \cdot a$ を与えます。したがって、マップは線形全射です。
3. $M = A$ の場合、$a$ の準同型は $\lambda_a \colon h \mapsto a h$ です。次に、$\lambda_a \circ \lambda_b = \lambda_{a b}$ と $\lambda_1 = 1$、つまり、$a \mapsto \lambda_a$ は、正しい $A$ 加群の準同型写像 $A \to A$ に対する代数の同型写像です。
:::

::: solution exr:yon-graph-compute
1. @thm:yon-lemma では、$|F(0)| = 2$ と $|F(1)| = 3$ があり、`Nats` では、$2$ と $3$ が見つかります。
2. エッジを $e_0 \colon 0 \to 1$、$e_1 \colon 1 \to 0$、および $e_2 \colon 1 \to 1$ と呼びます。グラフのマップは、各エッジをその端のイメージ間のエッジに送信します。両方の頂点を修正すると、同じ端を持つ唯一のエッジに各エッジが送信されるため、それがアイデンティティになります。両方の頂点を $1$ に送信すると、各エッジがループ $e_2$ に送信され、これがマップになります。両方の頂点を $0$ に送信する場合、$0$ にはループがないため、ループ $e_2$ にはイメージがありません。頂点を交換すると、$e_2$ には再びイメージがありません。したがって、$2$ マップがあります。
3. オブジェクトは $2$ 頂点と $3$ エッジです。射は $5$ 恒等式であり、各エッジの射はソースからの射 $u$ とターゲットからの射 $v$、つまり $5 + 6 = 11$ です。 @ex:yon-elements のように、終端となるオブジェクトはありません。エッジ $e_1$ と $e_2$ を削除します。グラフは $\operatorname{Hom}(-, 1)$ になり、エッジ $e_0$ は終端になります。
:::

::: solution exr:yon-lean-iso
米田埋め込みは完全に忠実であるため、`Yoneda.fullyFaithful` の `preimageIso` は同型を示します。

```lean
import Mathlib.CategoryTheory.Yoneda
open CategoryTheory

example {C : Type*} [Category C] (X Y : C) (e : yoneda.obj X ≅ yoneda.obj Y) : X ≅ Y :=
  Yoneda.fullyFaithful.preimageIso e
```

その射 $X \to Y$ は `e.hom.app (op X) (𝟙 X)` です。これは、@cor:yon-hom による変換 `e.hom` の $1_X$ における値、@cor:yon-iso の証明の射 $h$ です。
:::
