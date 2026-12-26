---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:adj-free
1. $3$ 文字の自由群から $\mathbb{Z}/2$ への準同型写像は、$3$ 文字から $\mathbb{Z}/2$ への写像であるため、$2^3 = 8$ が存在します。準同型 $\mathbb{Z}^3 \to \mathbb{Z}/2$ は $3$ 基底ベクトルの画像で固定されるので、$8$ も存在します。
2. $\bar\varphi(a b a^{-1}) = (1\,2)(1\,2\,3)(1\,2)$。右から左へ、$1 \mapsto 2 \mapsto 3 \mapsto 3$、$2 \mapsto 1 \mapsto 2 \mapsto 1$、$3 \mapsto 3 \mapsto 1 \mapsto 2$。したがって、値は $(1\,3\,2)$ です。
3. $F(u)$ はジェネレーター $c$ を文字 $b$ に送信し、したがって $c^n$ を $b^n$ に送信します。マップ $\varphi(\bar\varphi \circ F(u))$ は、$\bar\varphi \circ F(u)$ の文字 $c$ への制限であるため、$c$ を $\bar\varphi(b) = (1\,2\,3)$ に送信します。
:::

::: answer chk:adj-definition
1. $\varepsilon_A$ は、$\sum_a n_a e_a$ を $A$ の和 $\sum_a n_a a$ に送る準同型写像です。 $A = \mathbb{Z}/7$、$\varepsilon_A(3 e_1 - 2 e_5) = 3 \cdot 1 - 2 \cdot 5 = -7 \equiv 0$用。
2. $F(\eta_S)(s)$ は、$F(S)$ の 1 文字の単語 $s$ を文字とする 1 文字の単語です。カウントユニット $\varepsilon_{F(S)}$ は、$F(S)$ 内の単語の文字を乗算するため、この単語を $s$ に送信します。したがって、$\varepsilon_{F(S)} \circ F(\eta_S)$ は各ジェネレーターを修正し、それがアイデンティティとなります。
3. $F(f)$ は、各文字 $s$ を $F(U(G))$ の文字 $f(s)$ に送信し、$\varepsilon_G$ はこの文字を $G$ の要素 $f(s)$ に送信します。したがって、$\varepsilon_G \circ F(f)$ は $f$ と文字が一致する準同型です。 @thm:pres-universalというのは$\bar f$です。
:::

::: answer chk:adj-gallery
1. $Q_8$ の整流子のサブグループは $\{\pm 1\}$ なので、$Q_8^{\mathrm{ab}} = Q_8/\{\pm 1\} \cong (\mathbb{Z}/2)^2$ になります。準同型 $(\mathbb{Z}/2)^2 \to \mathbb{Z}/4$ は、2 つの生成器を最大次数 $2$ の要素 ($0$ と $2$) に送信します。したがって、$2 \cdot 2 = 4$ の準同型が存在します。
2. $f_\ast(\{1\}) = \{a\}$、$f^\ast(\{a\}) = \{1, 2\}$、$\forall_f(\{1, 3\}) = \{b\}$。$a$ のファイバー $\{1, 2\}$ は $\{1, 3\}$、および $\forall_f(\{1, 2\}) = \{a\}$ にないためです。
3. ユニットは、$Y$ から $X \times Y$ へのマップ $y \mapsto (\ast, y)$ に $\ast$ を送信します。 $3^{2 \cdot 2} = 81$ マップ $X \times Y \to Z$ と $(3^2)^2 = 81$ マップ $X \to Z^Y$ があります。
:::

::: answer chk:adj-reflective
1. $\mathbb{Q}/\mathbb{Z}$ のすべての要素には有限次数があるため、ねじれサブグループは $\mathbb{Z}/4 \oplus \mathbb{Q}/\mathbb{Z}$ です。したがって、反射は $\mathbb{Z}^2$ です。
2. $X$ の空ではない各オープン セットには $1$ が含まれるため、2 つの空ではないオープン セットは常に一致します。 $X$ からハウスドルフ空間への連続写像 $f$ が 2 つの値を取る場合、それらに関する素の開集合は素の空でない開集合に引き戻されます。したがって、$f$ は定数です。したがって、ハウスドルフ反射は点であり、$3$ 点を持つ離散空間への $3$ 連続マップが存在します。
3. $S \to U(D(S))$ という単位は同一性、同型写像であるため、$D$ は @thm:adj-reflective によって完全に忠実になります。指数 $D(U(X)) \to X$ は、$X$ が離散的である場合にのみ同型であるため、$U$ は完全に忠実ではありません。実際、$2$ 点の不連続空間から $2$ 点の離散空間への恒等写像は連続的ではありません。
:::

::: answer chk:adj-preserves
1. $S \sqcup T$ は、$\mathsf{Set}$ の $S$ と $T$ の連産品です。左側の随伴 $\mathbb{Z}[-]$ は余積を保持するため、$\mathbb{Z}[S \sqcup T]$ は $\mathsf{CRing}$ の $\mathbb{Z}[S]$ と $\mathbb{Z}[T]$ の余積になります。余積は同型まで一意なので、$\mathbb{Z}[S \sqcup T] \cong \mathbb{Z}[S] \otimes \mathbb{Z}[T]$。
2. いいえ、左共積は余積を保持します。 $\mathsf{Ab}$ における $\mathbb{Z}$ と $\mathbb{Z}$ の余積は $\mathbb{Z} \oplus \mathbb{Z}$ であり、これはアーベル分布ですが、$\mathsf{Grp}$ におけるそれらの余積は自由群 $\mathbb{Z} \ast \mathbb{Z}$ であり、これはアーベル分布ではありません。したがって、$I$ はこの余積を保存せず、左共積ではありません。
3. $U$ には左随伴 $D$ があるため、すべての制限が維持されます。右随伴 $I$ があるため、すべてのコリミットが保存されます。
:::

::: answer chk:adj-galois
1. $n \le k/3$ のときの $3n \le k$、つまり $n \le \lfloor k/3 \rfloor$。したがって、上部随伴物は $k \mapsto \lfloor k/3 \rfloor$ です。同様に、$\lceil k/3 \rceil \le n$ の場合は $k \le 3n$ となるため、$m$ には下位随伴の $k \mapsto \lceil k/3 \rceil$ があります。
2. チェーンは完全な格子です。 @prop:adj-galois-meets の双対により、モノトーン マップはすべての最小上限を保持するときに正確に上部随伴を持ちます。チェーン上のモノトーン マップはバイナリ マップを保持し、空のマップは $0$ であるため、条件は $f(0) = 0$ になります。マップは $f(0) = 0 \le f(1) \le f(2)$ で、そのうち $6$ があります。
3. $\{1, 2, 3\}$ の閉じたサブセットは、$\varnothing$、$\{1, 2\}$、$\{3\}$、および $\{1, 2, 3\}$ です。 $\{a, b, c\}$ の閉じたサブセットは、$\varnothing$、$\{a\}$、$\{b\}$、および $\{a, b\}$ です。次に、$f_\ast(\{1\} \cap \{2\}) = \varnothing$ですが、$f_\ast(\{1\}) \cap f_\ast(\{2\}) = \{a\}$です。
:::

::: answer chk:adj-equivalence
1. $\mathcal{C}_1$ は、ファイバー $\varnothing$、$\{1, 2\}$、$\{3\}$、および $\{1, 2, 3\}$ の結合を保持します。 $\mathcal{D}_1$ は、イメージ $\varnothing$、$\{a\}$、$\{b\}$、および $\{a, b\}$ のサブセットを保持します。
2. ユニットは$S$の正体なので、$\mathcal{C}_1$は$\mathsf{Set}$のすべてです。係数 $D(U(X)) \to X$ は、$X$ が離散的である場合にまさに同型です。したがって、$\mathcal{D}_1$ は離散空間のカテゴリであり、$\mathsf{Set}$ はそれに相当します。
3. $2! = 2$ 全単射 $X \to \{1, 2\}$ があり、各選択は随伴等価性を与えます。確かに、$R(X)$ は $\mathsf{FinOrd}$ にあり、$\beta_{I(A)} = 1$ は $\mathsf{FinOrd}$ の $A$ にあるため、$R(\beta_X) = \beta_{R(X)} \circ \beta_X \circ \beta_X^{-1} = 1$ になります。アイデンティティを単位として、これらは 2 つの三角形のアイデンティティです。
:::

## 演習

::: solution exr:adj-free-abelian-counit
ユニットは $a$ を $e_a$ に、$b$ を $e_b$ に送信します。カウントユニットは $\sum_x n_x e_x$ を $\mathbb{Z}/3$ の $\sum_x n_x x$ に送信し、$x$ は $0, 1, 2$ 上で実行されます。つまり$\varepsilon_A(2 e_1 + e_2) = 2 + 2 = 4 \equiv 1$。 $\varepsilon_A(e_x) = x$以降はオンになっています。 $\varepsilon_A(e_0) = 0$ から $e_0 \ne 0$ までは 1 対 1 ではありません。
:::

::: solution exr:adj-coproduct-count
$3^3 = 27$ マップ $X \sqcup Y \to Z$ および $3^2 \cdot 3^1 = 27$ ペアがあります。 $(2 \cdot 1)^3 = 8$ マップ、$Z \to X \times Y$、および $2^3 \cdot 1^3 = 8$ ペアがあります。最初の等価性は付加 $\sqcup \dashv \Delta$ であり、2 番目の等価性は $\Delta \dashv \times$ です。
:::

::: solution exr:adj-floor
整数 $k$ の場合、$k \le \lfloor r + n \rfloor$ は、$k \le r + n$、つまり $k - n \le r$、つまり $k - n \le \lfloor r \rfloor$、つまり $k \le \lfloor r \rfloor + n$ のときに正確に当てはまります。その下に同じ整数がある 2 つの整数は等しい。 2 番目の恒等式では、$k \le \lfloor \lfloor r \rfloor / m \rfloor$ は $k \le \lfloor r \rfloor / m$、つまり $km \le \lfloor r \rfloor$ のときに正確に保持されます。 $km$ は整数であるため、これは $km \le r$、つまり $k \le r/m$、つまり $k \le \lfloor r/m \rfloor$ の場合に正確に当てはまります。
:::

::: solution exr:adj-dihedral
整流子 $r s r^{-1} s^{-1} = r^2$ は整流子サブグループ内にあるため、このサブグループには $\{1, r^2\}$ が含まれます。商 $D_4/\{1, r^2\}$ は次数 $4$ を持ち、そのすべての要素の次数は最大でも $2$ であるため、アーベル関数であり、$(\mathbb{Z}/2)^2$ と同型です。したがって、整流子のサブグループは $\{1, r^2\}$ および $D_4^{\mathrm{ab}} \cong (\mathbb{Z}/2)^2$ になります。 @prop:adj-abelianization により、準同型 $D_4 \to \mathbb{C}^{\times}$ は準同型 $(\mathbb{Z}/2)^2 \to \mathbb{C}^{\times}$ になります。各ジェネレーターは $1$ または $-1$ になるため、$4$ があります。
:::

::: solution exr:adj-group-ring
環準同型 $h$ は、逆の $e_{g^{-1}}$ を持つユニット $e_g$ をユニットと $h(e_g e_{g'}) = h(e_{g g'})$ に送信するため、$g \mapsto h(e_g)$ は群準同型 $G \to R^{\times}$ になります。逆に、$k \colon G \to R^{\times}$を準同型とする。 $\mathbb{Z}[G]$ は $e_g$ 上でフリー アーベル行列であるため、加法マップ $h(\sum_g a_g e_g) = \sum_g a_g k(g)$ は明確に定義されています。 $h(e_g e_{g'}) = k(g g') = k(g) k(g')$ なので、基底では乗法なので、双線形性により、$h(e_1) = 1$ と環準同型です。 $e_g$ は $\mathbb{Z}[G]$ にまたがるので、これは $h(e_g) = k(g)$ との唯一のリング準同型です。群準同型 $u \colon G' \to G$ と環準同型 $v \colon R \to R'$ の場合、@eq:adj-natural の両側は $g'$ を $v(h(e_{u(g')}))$ に送信するため、全単射は自然です。 $G \to \mathbb{Z}[G]^{\times}$というユニットは$g \mapsto e_g$です。カウントユニット $\mathbb{Z}[R^{\times}] \to R$ は $\sum a_u e_u$ を $\sum a_u u$ に送信します。
:::

::: solution exr:adj-pi0
1. $x \in X$ とし、$U$ を $x$ のパス接続されたオープン近傍とします。 $U$ の各ポイントはパスによって $x$ に結合されているため、$U$ は $x$ のパス コンポーネント内にあります。したがって、パスコンポーネントはオープンです。離散空間への連続マップ $f$ は、パスのイメージが接続されており、離散空間の接続された部分集合が点であるため、各パス コンポーネント上で一定です。逆に、$f$ が各パス コンポーネントで定数である場合、$f^{-1}(V)$ はパス コンポーネントの結合であり、開いています。
2. パート 1 によると、連続マップ $X \to D(S)$ はマップ $\pi_0(X) \to S$ であり、そのパス コンポーネントに点を送信するマップ $q \colon X \to \pi_0(X)$ で構成されます。連続マップ $u \colon X' \to X$ はパス コンポーネントをパス コンポーネントに送信するため、$\pi_0$ は関手になります。 @eq:adj-natural の両側は $q$ と同じ順序のセットのマップで構成されているため、全単射は自然です。
3. $\mathbb{Q}$ のパスは接続されたサブセットであり、$\mathbb{Q}$ の接続されたサブセットはポイントです。したがって、各パス コンポーネントは点であり、$\pi_0(\mathbb{Q}) = \mathbb{Q}$ になります。 $0$ および $0$ での $1$ であるマップは、各パス コンポーネントで一定ですが、$\{0\}$ が $\mathbb{Q}$ で開いていないため、連続的ではありません。
:::

::: solution exr:adj-fractions
フィールド間のすべての準同型は 1 対 1 であるため、$\mathsf{Field}$ は $\mathsf{Dom}_1$ の完全なサブカテゴリです。 $R$ をドメイン、$K$ をフィールドとします。 @thm:idom-universal により、各 1 対 1 $\varphi \colon R \to K$ は、ちょうど 1 つのフィールド準同型 $\Phi \colon \operatorname{Frac} R \to K$ ($\iota(a) = a/1$) に対して $\Phi \circ \iota$ になります。したがって、$(\operatorname{Frac} R, \iota)$ は $R$ から包含への普遍的な矢印であり、@thm:adj-universal-arrows は単位 $\iota$ を伴う左随伴 $\operatorname{Frac}$ を与えます。したがって、$\mathsf{Field}$ は $\mathsf{Dom}_1$ に反映されます。インクルージョン $\mathbb{Z} \to \mathbb{Z}[i]$ はインクルージョン $\mathbb{Q} \to \mathbb{Q}(i)$、$a/b \mapsto a/b$ になります。
:::

::: solution exr:adj-ring-forgetful
左随伴は、初期オブジェクトを初期オブジェクトに送信します。初期環は $\mathbb{Z}$ で、その集合は無限であり、初期アーベル群は $\{0\}$ で、その集合は 1 つの点を持ちます。初期セットは空であるため、忘却関手は左随伴関数ではありません。包含 $\mathsf{Ab} \to \mathsf{Grp}$ には、@prop:adj-abelianization による左隣接 $(-)^{\mathrm{ab}}$ があるため、@thm:adj-preserves-limits による制限が維持されます。直接: アーベル群の積はアーベル群であり、$\mathsf{Grp}$ の積です。 2 つの準同型のイコライザーは、両方のカテゴリのサブグループ $\{x : f(x) = g(x)\}$ です。
:::

::: solution exr:adj-mono
$m \colon Y \to Y'$ を単型とし、$a, b \colon X \to G(Y)$ を $G(m) \circ a = G(m) \circ b$ とする。 @eq:adj-natural-inverse と $u = 1$、$\varphi^{-1}(G(m) \circ a) = m \circ \varphi^{-1}(a)$、および $b$ についても同様です。したがって、$m \circ \varphi^{-1}(a) = m \circ \varphi^{-1}(b)$、つまり $\varphi^{-1}(a) = \varphi^{-1}(b)$ と $a = b$ になります。忘却関手 $\mathsf{Grp} \to \mathsf{Set}$ は右随伴なので、$\mathsf{Grp}$ の各単型性を $\mathsf{Set}$ の単型性、つまり 1 対 1 マップに送信します。アーベル化は左随伴であり、1 対 1 包含 $A_3 \to S_3$ をゼロ マップ $\mathbb{Z}/3 \to \mathbb{Z}/2$ に送信しますが、これは単写ではありません。
:::

::: solution exr:adj-two-origins
2 つの原点を持つ直線では、一連の点 $1/n$ は両方の原点 $0_1$ と $0_2$ に収束します。ハウスドルフ空間の制限は一意であるため、ハウスドルフ空間への各連続マップは、$0_1$ と $0_2$ を同じポイントに送信します。 $0_1$ と $0_2$ を識別する商は $\mathbb{R}$ で、これはハウスドルフ空間です。したがって、リフレクションは $\mathbb{R}$ で、両方の原点を $0$ に送信するマップになります。 $\mathbb{R}$ の有限トポロジでは、2 つの空ではない開集合が常に一致します。ハウスドルフ空間への連続 $f$ が 2 つの値を取る場合、それらの周りの素な開集合は素の空でない開集合に引き戻されます。したがって、$f$ は一定であり、反射は点です。
:::

::: solution exr:adj-representable
$F \dashv G$ の場合、付加法により $\mathcal{C}(X, G(-)) \cong \mathcal{D}(F(X), -)$ となるため、関手は $F(X)$ で表されます。逆に、$\mathcal{C}(X, G(-))$ を $A$ で表し、自然同型 $\alpha \colon \mathcal{D}(A, -) \Rightarrow \mathcal{C}(X, G(-))$ を持たせます。 @cor:yon-covariant により、$\alpha$ は要素 $\eta = \alpha_A(1_A) \colon X \to G(A)$ によって $\alpha_Y(h) = G(h) \circ \eta$ で与えられます。 $\alpha_Y$ は全単射であるため、各 $f \colon X \to G(Y)$ は 1 つの $h$ に対して $G(h) \circ \eta$ になります。したがって、$(A, \eta)$ はユニバーサルアローであり、これは $\eta$ が関手のユニバーサル要素であるというステートメントです。各 $X$ に 1 つがある場合、@thm:adj-universal-arrows は左随伴を与えます。
:::

::: solution exr:adj-polarity
1. どちらの条件も、すべての $a \in A$ および $b \in B$ が $(a, b) \in R$ であることを示しています。
2. 2 つのマップは包含を逆にするため、$\mathcal{P}(X)$ と $\mathcal{P}(Y)^{\mathrm{op}}$ の間のガロア接続を形成します。 @prop:adj-galois-closure により、$A \mapsto A''$ は閉包演算子であり、閉集合は集合 $B'$ であり、2 つのマップは順序を逆にした $X$ と $Y$ の閉集合の間の逆全射です。集合 $B_i'$ の交差は $(\bigcup B_i)'$ であるため、閉じた集合は交差の下で閉じられます。したがって、それらは、交差が最大の下限であり、和集合の閉が最小の上限である完全な格子を形成します。
3. $A = \{2, 3\}$、$A' = \{6, 12\}$ の場合は公倍数、$A'' = \{1, 2, 3, 6\}$ の場合は $6$ と $12$ の公約数です。 $A = \{4\}$、$A' = \{4, 12\}$、$A'' = \{1, 2, 4\}$用。一般に、$B'$ は、$B$ の最大公約数のセット、または $B = \varnothing$ の場合は $X$ のすべてです。したがって、閉集合は、$\{1, 2, 3, 4, 6, 12\}$ の $d$ の $d$ の約数の 6 つの集合です。
:::

::: solution exr:adj-faithful
@thm:adj-reflective、$b \colon Y \to Y'$の$G(b) = \varphi(b \circ \varepsilon_Y)$の証明により。 $\varphi$ は全単射なので、$b \circ \varepsilon_Y = b' \circ \varepsilon_Y$ のときは正確に $G(b) = G(b')$ になります。したがって、$G$ は、$b \circ \varepsilon_Y = b' \circ \varepsilon_Y$ がすべての $Y'$ に対して $b = b'$ を意味する場合、つまり、各 $\varepsilon_Y$ が準同型である場合に正確に忠実になります。二重に、$F$ は、各 $\eta_X$ が単型である場合に正確に忠実です。 $D \dashv U$ の場合、係数 $D(U(X)) \to X$ は点の単位マップであり、上にあるため、$\mathsf{Top}$ の準同型写像になります。そして、声明が予測しているように、$U$は忠実です。
:::

::: solution exr:adj-reflective-limits
1. $p_i \colon L \to D(i)$ を限界円錐とします。各 $D(i)$ は $\mathcal{A}$ 内にあるため、$p_i$ は $q_i \colon R(L) \to D(i)$ を含む $q_i \circ \eta_L$ として考慮されます。一意性により、$q_i$ は円錐を形成するため、$p_i \circ s = q_i$ を備えた $s \colon R(L) \to L$ が存在します。次に、$p_i \circ s \circ \eta_L = p_i$、つまり $s \circ \eta_L = 1_L$ です。また、$\eta_L \circ s \circ \eta_L = \eta_L$、および $\eta_L \circ s$ と $1_{R(L)}$ の両方は、$\eta_L$ から $\eta_L$ までを因数分解するため、一意性により同等です。したがって、$\eta_L$ は同型写像であり、$\mathcal{A}$ がフルであるため、錐体 $q_i$ を伴う $R(L)$ は、$\mathcal{A}$ における $D$ の制限となります。
2. $s_i \colon D(i) \to S$ を限界ココネとします。 $\mathcal{A}$ がいっぱいであるため、マップ $\eta_S \circ s_i \colon D(i) \to R(S)$ は $\mathcal{A}$ でココネを形成します。 $\mathcal{A}$ のオブジェクト $A$ の場合、$D$ から $A$ までのココネは、$I \circ D$ から $I(A)$ までのココネです。それらは射 $S \to I(A)$ に対応し、$\eta_S$ の普遍的性質により射 $R(S) \to A$ に対応します。したがって、$A$ への各ココネは、マップ $\eta_S \circ s_i$ を通じて正確に 1 つの方法で因数分解され、$R(S)$ は $D$ の限界となります。
3. $\mathsf{Top}$ は完全かつ共完全 (@thm:lim-top) であり、$\mathsf{CHaus}$ は @prop:adj-stone-cech によって反映されるため、パート 1 と 2 は、$\mathsf{CHaus}$ が完全かつ共完全であることを示しています。 2 つのコンパクト ハウスドルフ空間の共積は、それらの素結合であり、コンパクト ハウスドルフであるため、反射によって変更されません。可算多くの点の共積は、離散空間 $\mathbb{N}$ の反映である $\beta \mathbb{N}$ です。
:::

::: solution exr:adj-kan
1. 準同型写像 $A \otimes B \to C$ は双線形写像 $A \times B \to C$ であり、双線形写像 $\beta$ は $A$ から $\operatorname{Hom}(B, C)$ までの準同型写像 $a \mapsto \beta(a, -)$ です。 $u \colon A' \to A$ と $k \colon C \to C'$ で合成すると、両側で同じように動作するため、全単射が自然になります。
2. @thm:adj-preserves-limits により、左随伴 $- \otimes B$ は、等化器である直接和やコーカーネルなどのコリミットを保持します。右側の随伴 $\operatorname{Hom}(B, -)$ は、製品やカーネルなどの制限を保持します。
3. $\mathbb{Z}/m$ は $m \colon \mathbb{Z} \to \mathbb{Z}$ のコアカーネルです。 $\mathbb{Z}/n$ でテンソリングし、$\mathbb{Z} \otimes \mathbb{Z}/n \cong \mathbb{Z}/n$ を使用すると、$\mathbb{Z}/m \otimes \mathbb{Z}/n$ が $\mathbb{Z}/n$ での $m$ による乗算のコカーネルであることがわかります。そのイメージは $\gcd(m, n)$ によって生成されたサブグループであるため、コーカーネルは $\mathbb{Z}/\gcd(m, n)$ です。
:::

::: solution exr:adj-lawvere
1. $\exists_p(A) \subseteq B$ は、$(x, y) \in A$ は $y \in B$、つまり $A \subseteq p^{-1}(B)$ を意味すると述べています。そして、$p^{-1}(B) \subseteq A$ は、$y \in B$ はすべての $x$ に対して $(x, y) \in A$ を意味し、つまり $B \subseteq \forall_p(A)$ であると述べています。 $f = p$用の@sec:adj-galleryの$f_\ast$と$\forall_f$です。
2. 左アジョイントは最小上限を保持し、右アジョイントは最大下限を保持します (@thm:adj-preserves-limits)。 $A = \{0\} \times Y$ と $B = \{1\} \times Y$、$\forall_p(A) = \forall_p(B) = \varnothing$ ではあるが $\forall_p(A \cup B) = Y$。
3. 両側が$y' \in Y'$のセットで、一部の$x \in X$は$(x, g(y')) \in A$になります。
:::

::: solution exr:adj-galois-compute
1. $f$ のファイバーは $\{0, 1\}$、$\{2\}$、$\{3\}$ です。したがって、$2$ のファイバー $\{3\}$ は $\{0, 1, 2\}$ にないため、$f_\ast(\{0, 3\}) = \{0, 2\}$、マスク $5$、および $\forall_f(\{0, 1, 2\}) = \{0, 1\}$、マスク $3$ になります。プログラムは同じ値を見つけます。
2. $\{0, 1, 2, 3\}$ の閉じたサブセットは、繊維の $8$ 結合です。 $f$ がオンであるため、$\{0, 1, 2\}$ のすべての $8$ サブセットが閉じられます。両方のリストの長さは $8$ です。
3. 上部への定数マップはすべての最大下限を保持するため、下位随伴が存在します。$x \le G(y)$ はすべての $y$ に当てはまり、最小の $y$ は $\varnothing$ です。したがって、`LeftAdjoint` は定数マップ $\varnothing$ を返します。
:::

::: solution exr:adj-lean-triangle
最初のステートメントはフィールド `right_triangle_components` で、2 番目のステートメントは `homEquiv_unit` から続き、転置を `adj.unit.app _ ≫ G.map _` に書き換えます。

```lean
import Mathlib.CategoryTheory.Adjunction.Basic
open CategoryTheory

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (Y : D) :
    adj.unit.app (G.obj Y) ≫ G.map (adj.counit.app Y) = 𝟙 (G.obj Y) :=
  adj.right_triangle_components Y

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (Y : D) :
    adj.homEquiv (G.obj Y) Y (adj.counit.app Y) = 𝟙 (G.obj Y) := by
  rw [Adjunction.homEquiv_unit, adj.right_triangle_components]
```

2 番目の証明は、@thm:adj-unit-counit の計算 $\varphi(\varepsilon_Y) = G(\varepsilon_Y) \circ \eta_{G(Y)} = 1_{G(Y)}$ です。
:::
