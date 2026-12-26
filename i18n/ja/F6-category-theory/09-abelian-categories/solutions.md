---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:abc-zero
1. 値 $d$ の定数マップ: $a$ および $b$ を基点 $d$ に送信します。
2. いいえ。フィールドの準同型により特性が維持されるため、$\mathbb{F}_2$ と $\mathbb{Q}$ の両方に対して準同型を持つフィールドはありません。したがって、初期オブジェクトもゼロ オブジェクトも存在しません。
3. セット $\operatorname{Hom}(0, 0)$ には、$1_0$ と $0_{0, 0}$ の両方である 1 つの要素があります。 $1_X = 0_{X, X}$ の場合、各 $f \colon X \to Y$ は $f = f \circ 1_X = f \circ 0 = 0$ を満たすため、$\operatorname{Hom}(X, Y)$ には 1 つの要素があり、$X$ が初期値になります。二重に、$X$ は端末であるため、ゼロ オブジェクトです。
:::

::: answer chk:abc-additive
1. $i_1(x) = (x, 0)$、$i_2(y) = (0, y)$、$p_1(x, y) = x$、$p_2(x, y) = y$。次に、$p_1 i_1 = 1$、$p_2 i_2 = 1$、$p_2 i_1 = 0$、$p_1 i_2 = 0$、$(i_1 p_1 + i_2 p_2)(x, y) = (x, 0) + (0, y) = (x, y)$。
2. マトリックス $\left(\begin{smallmatrix} 1 & -h \\ 0 & 1 \end{smallmatrix}\right)$。 @prop:abc-matrices により、両方の注文の製品にはエントリ $1$、$h - h = 0$、$0$、および $1$ が含まれます。
3. いいえ。その唯一のオブジェクト $\ast$ には $1 \ne 0$ があるため、ゼロ オブジェクトではありません。双積 $\ast \oplus \ast = \ast$ には、$p_1 i_1 = 1$、つまり $i_1 = \pm 1$、および $p_2 i_1 = 0$、つまり $p_2 = 0$ の整数が必要になります。それは$p_2 i_2 = 1$と矛盾します。
:::

::: answer chk:abc-kernels
1. カーネルは$\{0, 3, 6, 9\} \cong \mathbb{Z}/4$です。画像は $\{0, 4, 8\}$ なので、コーカーネルは $(\mathbb{Z}/12)/\{0, 4, 8\} \cong \mathbb{Z}/4$ です。
2. サブグループ $A_3$ は正常なので、コーカーネルは符号マップ $S_3 \to S_3 / A_3 \cong \mathbb{Z}/2$ です。
3. $2 \cdot (-2) + 4 \cdot 1 = 0$ とエントリに gcd $1$ があるため、カーネルは $(-2, 1)$ によってスパンされます。画像は $2 \mathbb{Z}$ なので、コーカーネルは $\mathbb{Z}/2$ です。
:::

::: answer chk:abc-abelian
1. カーネルは $\{0, 4, 8\}$ および $\bar f(x + \{0, 4, 8\}) = 2x$ です。 $0$、$1$、$2$、$3$ の剰余類を $0$、$2$、$4$、$6$ に送信します。
2. いいえ: そのコーカーネル $\mathbb{Q}/\mathbb{Z}$ は $0$ ではありません。カーネルは $0$ なので、コイメージは $\mathbb{Z}$ です。画像は $\mathbb{Q} \to \mathbb{Q}/\mathbb{Z}$ のカーネル、つまり $\mathbb{Z}$ と $\bar f = 1$ です。
3. 画像は$\{(2a, 4a)\}$、@prop:abc-free-not-abelianの証明のセット$S$は$\mathbb{Z} (1, 2)$です。したがって、コーカーネルは $\mathbb{Z}^2 \to \mathbb{Z}$、$(x, y) \mapsto y - 2x$ です。 $\mathsf{Ab}$ では、コーカーネルは $\mathbb{Z} \oplus \mathbb{Z}/2$ です。
:::

::: answer chk:abc-exact
1. はい。マップ $x \mapsto 4x$ は $4 \cdot 3 = 12$ 以来明確に定義されており、イメージ $\{0, 4, 8\}$ と単射的です。それが、縮小MOD $4$のカーネルです。
2. $\operatorname{Hom}(\mathbb{Z}/3, A)$ は、要素 $a$ と $3a = 0$ のセットです。これにより $0 \to \mathbb{Z}/3 \to \{0, 4, 8\} \to 0 \to 0$ が得られ、最初のマップ $x \mapsto 4x$ は同型写像です。したがって、結果は右側でも正確です。 $\mathbb{Z}/12 \cong \mathbb{Z}/3 \oplus \mathbb{Z}/4$ 以降、シーケンスが分割されます。
3. はい。 $f \oplus f$ のカーネルとイメージは $f$ のカーネルとイメージの合計であるため、シーケンスはその倍精度が正確であれば正確です。
:::

::: answer chk:abc-chase
1. パート 1 では $a_5$ を使用しません。
2. 6 つのグループは、$\ker a = \ker b = \mathbb{Z}$、$\ker c = \mathbb{Z}/2$、$\operatorname{coker} a = \operatorname{coker} b = \mathbb{Z}$、$\operatorname{coker} c = \mathbb{Z}/2$ です。 $\delta(1)$ を計算するには、$1$ を $y = 1$ にリフトします。次に、$b(y) = 0 = i'(0)$、つまり $\delta = 0$ です。 $\mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \xrightarrow{0} \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2$ というシーケンスは正確です。
3. ここでは、$A = B = \mathbb{Z}$、$C = 0$、$a = b = 3$、$c = 0$です。すべてのカーネルは $0$、$\operatorname{coker} a = \operatorname{coker} b = \mathbb{Z}/3$、および $\operatorname{coker} c = 0$ です。シーケンスは$0 \to 0 \to 0 \to \mathbb{Z}/3 \xrightarrow{1} \mathbb{Z}/3 \to 0$です。
:::

::: answer chk:abc-embedding
1. $F(X) = 0$の場合は$F(1_X) = 1_{F(X)} = 0 = F(0_{X, X})$。 $F$ は忠実なので、$1_X = 0$、$X$ はゼロ オブジェクトです。
2. いいえ、マップ $\mathbb{Z} \oplus \mathbb{Z} \to \mathbb{Z} \oplus \mathbb{Z}$ は整数の $2 \times 2$ 行列であり、関手のイメージは行列 $\left(\begin{smallmatrix} n & 0 \\ 0 & n \end{smallmatrix}\right)$ で構成されます。スワップ$\left(\begin{smallmatrix} 0 & 1 \\ 1 & 0 \end{smallmatrix}\right)$は画像にはありません。
3. 追いかけると、モジュールの準同型 $F(\ker c) \to F(\operatorname{coker} a)$ として $\delta$ が得られます。 Fullness は、$F$ がそれに送信する $\mathcal{A}_0$ の射を与えます。
:::

## 演習

::: solution exr:abc-module-zero
ゼロ モジュールは、各モジュールに対して、および各モジュールからの準同型を 1 つだけ持つため、ゼロ オブジェクトです。ゼロ射影 $M \to 0 \to N$ は、$m$ を $0$ に送信し、次に $0$ に送信するため、$\operatorname{Hom}(M, N)$ のゼロになります。ユニット付きの可換リングのカテゴリでは、$\mathbb{Z}$ が初期であり、ゼロ リングが終端です。ゼロ オブジェクトは両方と同型になります。しかし、$1 = 0$ を $1 \ne 0$ に送信することになるため、ゼロリングから $\mathbb{Z}$ への準同型はありません。したがって、ゼロオブジェクトは存在しません。
:::

::: solution exr:abc-kernel-equalizer
$f$ と $0$ のイコライザーは、$e$ と $f e = 0 e = 0$ の射であり、$g$ と $f g = 0 g = 0$ がちょうど 1 つの方法で $e$ を因数分解するようになります。これがカーネルの定義です。ここでは $(f - g)(x, y) = -2x + 2y$、カーネルは $\{(t, t)\}$ です。したがって、イコライザーは $\mathbb{Z} \to \mathbb{Z}^2$、$t \mapsto (t, t)$、そして実際には $f(t, t) = 2t = g(t, t)$ です。
:::

::: solution exr:abc-biproduct-z2
@thm:abc-biproduct とは、$B$ は、注射剤 $i_1$ および $i_2$ との併製品です。方程式 $p_1 i_1 = 1$ と $p_1 i_2 = 0$ は余積の普遍的性質の一意性によって $p_1$ を固定し、同様に $p_2$ を固定します。ここで、$p_1(x, 0) = x$ と $p_1(x, x) = 0$ は $p_1(0, 1) = 0 - 1 = 1$ となるため、$p_1(a, b) = a + b$ になります。そして、$p_2(x, 0) = 0$ と $p_2(x, x) = x$ は $p_2(a, b) = b$ になります。チェック：$(i_1 p_1 + i_2 p_2)(a, b) = (a + b, 0) + (b, b) = (a + 2b, b) = (a, b)$。
:::

::: solution exr:abc-three-groups
1. それぞれの場所で正確に。マップ $x \mapsto 3x$ は、縮小モジュール $3$ のカーネルであるイメージ $\{0, 3\}$ を注入的であり、縮小が開始されます。
2. $\mathbb{Z}/2$ と最初の $\mathbb{Z}/4$ で正確に: 最初のマップのイメージは $\{0, 2\}$ で、これが 2 番目のマップのカーネルです。 2 番目のマップの画像 $\{0, 2\}$ は $\mathbb{Z}/4$ のすべてではないため、最後の $\mathbb{Z}/4$ は正確ではありません。
3. $\mathbb{Z}/4$ 上の $x \mapsto 2x$ のイメージとカーネルは両方とも $\{0, 2\}$ であるため、内側の 2 つの場所が正確です。
:::

::: solution exr:abc-epi-cancel
$f$がエピで$h f = 0 = 0 f$なら$h = 0$。逆に、$h f = h' f$であれば$(h - h') f = 0$、つまり$h = h'$となります。射 $h$ は、$h = 0$ のときに $Y \to 0$ を因数分解するため、$Y \to 0$ は、$h f = 0$ を含む各 $h$ が $0$ のとき、正確に $f$ のコカーネルになります。 $S_3$ では、$(1\,2)$ の共役は 3 つの転置であり、$S_3$ が生成されます。したがって、$\{e, (1\,2)\}$ の通常のクロージャーは $S_3$ で、コーカーネルは $S_3 \to 0$ です。インクルージョンはオンではないため、@thm:cat-epi-grp では準同型ではありません。
:::

::: solution exr:abc-finite-abelian
有限アーベル群の部分群、商、および有限直接和は有限です。したがって、完全なサブカテゴリには、$0$、副産物、および $\mathsf{Ab}$ のカーネルとコーカーネルが含まれます。サブカテゴリにある $\mathsf{Ab}$ のカーネルはそこにあるカーネルであり、同じことがコーカーネルにも当てはまります。したがって、共像、画像、およびマップ $\bar f$ は $\mathsf{Ab}$ のものであり、マップ $\bar f$ は同型です。 @thm:abc-coimage-image では、サブカテゴリはアーベル関数であり、包含によってカーネルとコーカーネルが保持されるため、正確です。 $p$ の次数群も同様に閉じているため、アーベル圏を形成します。有限循環群ではそうではありません。サブカテゴリの $\mathbb{Z}/2$ と $\mathbb{Z}/2$ の双積は、$\mathsf{Ab}$ の 5 つの方程式を満たすため、循環的ではない $\mathbb{Z}/2 \oplus \mathbb{Z}/2$ と同型です。したがって、サブカテゴリは追加的ではありません。
:::

::: solution exr:abc-grp-not-additive
$\mathsf{Grp}$ が preadditive 構造を持っていたとします。製品 $\mathbb{Z}/2 \times \mathbb{Z}/2$ が存在するため、@thm:abc-biproduct によって、それは $\mathbb{Z}/2$ と $\mathbb{Z}/2$ の連製品にもなります。余積は同型まで一意であり、$\mathsf{Grp}$ の余積は自由積 $\mathbb{Z}/2 \ast \mathbb{Z}/2$ です。 $abab \cdots ab$ という単語が縮小されて区別されるため、それは無限です。次数 $4$ の群はこれと同型ではありません。 2 番目の部分では、それ自体との同一性の点単位の積は $x \mapsto x^2$ です。次に、$(1\,2)^2 (2\,3)^2 = e$ですが、$((1\,2)(2\,3))^2$は$3$サイクルの2乗であり、$e$ではありません。したがって、$x \mapsto x^2$ は $S_3$ の準同型ではありません。
:::

::: solution exr:abc-hom-not-right-exact
マップ $\mathbb{Z}/2 \to A$ は、$2a = 0$ を持つ要素 $a$ です。したがって、$\operatorname{Hom}(\mathbb{Z}/2, \mathbb{Z}) = 0$ と $\operatorname{Hom}(\mathbb{Z}/2, \mathbb{Z}/2) = \mathbb{Z}/2$、結果は $0 \to 0 \to 0 \to \mathbb{Z}/2 \to 0$ になります。最初の 3 桁は正確ですが、$0 \to \mathbb{Z}/2$ がオンになっていないため、$\mathbb{Z}/2$ では正確ではありません。関手 $\operatorname{Hom}(-, \mathbb{Z})$ は $0 \to \operatorname{Hom}(\mathbb{Z}/2, \mathbb{Z}) \to \operatorname{Hom}(\mathbb{Z}, \mathbb{Z}) \to \operatorname{Hom}(\mathbb{Z}, \mathbb{Z}) \to 0$、つまり $h \mapsto h \circ 2$ が 2 倍になるため $0 \to 0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to 0$ を与えます。 $2$ の乗算がオンになっていないため、右端の順序が正確ではありません。
:::

::: solution exr:abc-split-additive
関手 $F$ は、和、合成、ゼロ、単位を保持します。したがって、$F(i_1)$、$F(i_2)$、$F(p_1)$、$F(p_2)$ は 5 つの方程式を満たし、$F(A \oplus C)$ は $F(A)$ と $F(C)$ の副積になります。どのバイプロダクトでも、シーケンス $0 \to A \xrightarrow{i_1} A \oplus C \xrightarrow{p_2} C \to 0$ は正確です。実際、$i_1$ は $p_1 i_1 = 1$ 以来モノラルであり、$p_2$ は $p_2 i_2 = 1$ 以来エピであり、$p_2 i_1 = 0$ です。 $p_2 h = 0$ の場合は $h = (i_1 p_1 + i_2 p_2) h = i_1 (p_1 h)$ となるため、$i_1$ は $p_2$ のカーネルになります。分割完全配列はそのような配列と同型であり、$F$ は配列の同型を保持します。最後の部分では、$- \otimes \mathbb{Z}/2$ は $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ を $\mathbb{Z}/2 \xrightarrow{0} \mathbb{Z}/2 \to \mathbb{Z}/2 \to 0$ に送信し、最初のマップは単射的ではありません。このシーケンスは分割されません。
:::

::: solution exr:abc-prove-biproduct
$g_1 \colon A \to Y$ と $g_2 \colon B \to Y$ とし、$u = g_1 p_1 + g_2 p_2$ を置きます。次に、同様に$u i_1 = g_1 p_1 i_1 + g_2 p_2 i_1 = g_1$、$u i_2 = g_2$となります。 $v i_1 = g_1$ と $v i_2 = g_2$ の場合は、$v = v (i_1 p_1 + i_2 p_2) = g_1 p_1 + g_2 p_2 = u$。したがって、$A \oplus B$ は連産品です。 $n$ オブジェクトの場合、$f_j \colon X \to A_j$ を指定すると、$u = \sum_j i_j f_j$ となります。次に、$p_k u = f_k$、およびすべての $k$ の $p_k v = f_k$ を含む各 $v$ は、$v = \sum_j i_j p_j v = u$ を満たします。余積は $u = \sum_j g_j p_j$ と同じ引数です。
:::

::: solution exr:abc-prove-five
$u \in B_3$ にしましょう。 $a_4$はエピなので、一部の$x_4 \in A_4$は$g_3(u) = a_4(x_4)$。次に、$a_5(f_4(x_4)) = g_4(a_4(x_4)) = g_4(g_3(u)) = 0$、つまり $f_4(x_4) = 0$ は $a_5$ としてモノラルになります。正確には、$A_4$、一部の $x_3 \in A_3$ では $x_4 = f_3(x_3)$ です。次に、$g_3(a_3(x_3)) = a_4(f_3(x_3)) = g_3(u)$、つまり $g_3(u - a_3(x_3)) = 0$ です。正確には、$B_3$、一部の $w \in B_2$ では $u - a_3(x_3) = g_2(w)$ です。 $a_2$はエピなので、一部の$x_2 \in A_2$は$w = a_2(x_2)$。次に、$a_3(f_2(x_2)) = g_2(a_2(x_2)) = u - a_3(x_3)$、つまり $u = a_3(x_3 + f_2(x_2))$ です。つまり$a_3$はエピです。
:::

::: solution exr:abc-prove-snake
$\ker b$: 複合 $\ker a \to \ker b \to \ker c$ は $p i = 0$ です。 $y \in \ker b$を$p(y) = 0$にしましょう。次に、一部の $x \in A$ と $i'(a(x)) = b(i(x)) = 0$ の場合は $y = i(x)$ となるため、$a(x) = 0$ は $i'$ としてモノラルになります。したがって、$y$ は $\ker a$ から来ています。

$\operatorname{coker} b$: 複合は $p' i' = 0$ によって誘導されます。 $v \in B'$ と $p'(v) \in \operatorname{im} c$ を合わせて、$p'(v) = c(z)$ とします。 $p$はエピなので、一部の$y \in B$は$z = p(y)$、$p'(v) = c(p(y)) = p'(b(y))$。つまり、一部の$x \in A'$は$v - b(y) = i'(x)$、$\operatorname{coker} b$の$v$のクラスは$x + \operatorname{im} a$のイメージになります。

$i$ がモノラルの場合、その制限 $\ker a \to \ker b$ はモノラルになります。 $p'$ がエピの場合、一部の $v$ では各 $w \in C'$ が $p'(v)$ となるため、$\operatorname{coker} c$ の $w$ のクラスは $v$ のクラスのイメージになります。
:::

::: solution exr:abc-prove-adjoint
左随伴は、@thm:adj-preserves-limits の双対によってすべての限界を維持します。 $F$ は加法的であるため、$f$ のコカーネルは、$f$、$0$、および $F(0) = 0$ のコイコライザーです。したがって、$F$ は、$f$ のコーカーネルを $F(f)$ のコーカーネルに送信します。 $A \to B \to C \to 0$ が正確であれば、$B \to C$ は $A \to B$ のコカーネルです。したがって、$F(B) \to F(C)$ は $F(A) \to F(B)$ のコカーネルであり、$F(A) \to F(B) \to F(C) \to 0$ は正確です。
:::

::: solution exr:abc-prove-coimage
$f$ のカーネルはインクルージョン $k \colon \ker f \to M$ です。 @def:abc-kernel の後の最初のインスタンスでは、そのコアカーネルは商マップ $q \colon M \to M / \ker f$ になります。ということで$\operatorname{coim} f = M / \ker f$。 $f$ のコーカーネルは $N \to N / f(M)$ であり、そのカーネルは $f(M)$ の内包 $i$ です。つまり$\operatorname{im} f = f(M)$。マップ $\bar f$ は $i \bar f q = f$ の固有マップですので、$\bar f(m + \ker f) = f(m)$ になります。これは @thm:modh-isomorphism-theorems の同型写像です。カテゴリ $\mathsf{Mod}_R$ は加法的でカーネルとコーカーネルがあり、それぞれの $\bar f$ は同型写像であるため、@thm:abc-coimage-image によるアーベルです。
:::

::: solution exr:abc-grothendieck
1. 直和 $\bigoplus_i A_i$ は余積であるため、AB3 が成り立ちます。有向集合 $I$ に対するコリミットは、$(i, x)$ と $x \in A_i$ のペアの集合であり、両方のインデックスより上の $k$ を含む一部の $A_k$ でイメージが一致する場合、2 つのペアは等しいです。コリミットはコーカーネルと交換できるため、シーケンスのコリミットは中央と右端で正確になります。左端では、$B_j$ のコリミットで $x \in A_i$ を $0$ にマップします。次に、ある $B_k$ のイメージは $0$ であるため、$A_k \to B_k$ は単射であるため、$A_k$ のイメージは $0$ になります。したがって、コリミットでは $x$ は $0$ になります。こちらはAB5です。直接和はその有限部分和の有向極限であり、単写性の有限和は単なので、AB4 が成り立ちます。
2. カーネルと積のイメージは座標ごとに計算されるため、アーベル群の正確なシーケンスの積は正確です。これは AB4\* です。 AB5\* の場合、包含 $p^{n + 1} \mathbb{Z} \to p^n \mathbb{Z}$、$\mathbb{Z}$ の同一性、および削減 $\mathbb{Z}/p^{n + 1} \to \mathbb{Z}/p^n$ を使用して、$n$ を超える制限を取得します。制限は、$\bigcap_n p^n \mathbb{Z} = 0$、次に $\mathbb{Z}$、および $p$ 進整数のグループ $\mathbb{Z}_p$ です。グループ $\mathbb{Z}_p$ は不可算で、$\mathbb{Z}$ は可算であるため、$\mathbb{Z} \to \mathbb{Z}_p$ はオンになりません。リミット シーケンス $0 \to 0 \to \mathbb{Z} \to \mathbb{Z}_p \to 0$ は正確ではありません。
3. 有限群 $C$ が $\mathbb{Z}/2$ の可算多数のコピーの共積であると仮定します。この場合、$\operatorname{Hom}(C, \mathbb{Z}/2)$ は、$\mathbb{Z}/2$ の要素のシーケンスの無限セットと全単射になります。しかし、$C$ は有限であるため、$\operatorname{Hom}(C, \mathbb{Z}/2)$ も有限です。
:::

::: solution exr:abc-mitchell
$\mathcal{B}_0$ を $S$ の完全なサブカテゴリおよびゼロ オブジェクトとします。 $\mathcal{B}_n$ が与えられた場合、$\mathcal{B}_n$ の各射のカーネルとコーカーネル、およびそのオブジェクトの各ペアの副積を選択します。 $\mathcal{B}_{n + 1}$ をこれらのオブジェクトと $\mathcal{B}_n$ のオブジェクトの完全なサブカテゴリとします。 $\mathcal{A}$ のホムセットはセットであるため、各ステップでオブジェクトのセットが追加されます。 $\mathcal{A}_0$ を、すべての $\mathcal{B}_n$ のオブジェクトの結合における完全なサブカテゴリとします。小さいです。 $\mathcal{A}_0$ の各射またはオブジェクトのペアは $\mathcal{B}_n$ にあるため、その選択されたカーネル、コーカーネル、および副積は $\mathcal{B}_{n + 1}$ にあります。これらは、完全なサブカテゴリ $\mathcal{A}_0$ でその普遍的なプロパティを保持します。したがって、$\mathcal{A}_0$ はカーネルとコーカーネルと加算され、そのコイメージ、イメージ、およびマップ $\bar f$ は $\mathcal{A}$ のものになります。 $\mathcal{A}_0$ はフルであるため、各 $\bar f$ の逆数は $\mathcal{A}_0$ にあります。 @thm:abc-coimage-image により、$\mathcal{A}_0$ はアーベル関数であり、包含は正確です。

5 つの補題については、$S$ を図の 10 個のオブジェクトとし、$F \colon \mathcal{A}_0 \to \mathsf{Mod}_R$ を @thm:abc-freyd-mitchell と同様にします。厳密関手は正確な行、単型性、準同型、および同型を保持するため、図のイメージは $\mathsf{Mod}_R$ の @thm:abc-five の仮説を満たします。したがって、$F(a_3)$ は同型写像です。忠実な厳密関手は単型性と準型性を反映するため、$a_3$ は $\mathcal{A}_0$ ではモノラルおよびエピであり、したがって、そこでと $\mathcal{A}$ では同型になります。
:::

::: solution exr:abc-compute
$k = 1, 2, 4, 5, 7, 8$ の場合、番号 $k$ は、ユニット mod $9$ および mod $3$ です。したがって、3 つの垂直マップは同型写像であり、`Sequence` は次数 $1, 1, 1, 1, 1, 1$ を返します。 $k = 3$ および $k = 6$ の場合、マップ $a$ および $c$ は、$3 \mid k$ 以降、$0$ になります。マップ $b$ にはカーネルとイメージ $\{0, 3, 6\}$ があります。したがって、`Sequence` は注文 $3, 3, 3, 3, 3, 3$ を返します。 $k = 3$の場合は、$z \in \{0, 1, 2\}$を$\mathbb{Z}/9$の$y = z$に持ち上げます。次に、$b(y) = 3z = i'(z)$、したがって $\delta(z) = z$、および `Delta` は、$\operatorname{coker} a = \mathbb{Z}/3$ 内の $z$ のインデックスを返します。つまり、$\delta$ は $\mathbb{Z}/3$ の正体です。 $k = 6$ の場合も同じ手順で $\delta(z) = 2z$ が得られます。 $k = 3$ のシーケンスでは、マップ $\ker a \to \ker b$ は同型 $x \mapsto 3x$、マップ $\ker b \to \ker c$ は $0$、$\delta$ は同型、$\operatorname{coker} a \to \operatorname{coker} b$ は $0$、$\operatorname{coker} b \to \operatorname{coker} c$ は同型です。これは正確さと一致します。
:::

::: solution exr:abc-lean
$a$ および $b$ と `a ≫ f = b ≫ f` の 2 つの射は、`Preadditive.sub_comp` により `(a - b) ≫ f = 0` を与えます。仮説により `a - b = 0` が得られ、`sub_eq_zero` はこれを `a = b` に変換します。

```lean
import Mathlib.CategoryTheory.Preadditive.Basic
open CategoryTheory

example {C : Type*} [Category C] [Preadditive C] {X Y : C} (f : X ⟶ Y)
    (h : ∀ {Z : C} (g : Z ⟶ X), g ≫ f = 0 → g = 0) : Mono f := by
  constructor
  intro Z a b w
  have hz : (a - b) ≫ f = 0 := by rw [Preadditive.sub_comp, w, sub_self]
  exact sub_eq_zero.mp (h _ hz)
```

Mathlib では、この結果は `Preadditive.mono_of_cancel_zero` となり、等価性は `Preadditive.mono_iff_cancel_zero` となります。
:::
