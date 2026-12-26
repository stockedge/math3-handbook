---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:lim-products
1. すべての $x$ の $0 \le x$ なので、最小要素 $0$ が初期値となり、射 $0 \to x$ が 1 つだけ存在します。終端オブジェクトが最大の要素となるため、終端オブジェクトは存在しません。
2. $\langle f, g \rangle(t) = (t^2, t + 1)$。たとえば、$2$ を $(4, 3)$ に送信します。
3. 積は最大公約数 $1$、余積は最小公倍数 $12$ です。
:::

::: answer chk:lim-equalizers
1. イコライザーは $\{x : x^2 = x\} = \{0, 1\}$ で、$\mathbb{R}$ に組み込まれています。
2. 違いは$n \mapsto -3n$で、画像は$3\mathbb{Z}$です。したがって、コイコライザーは$\mathbb{Z} \to \mathbb{Z}/3$です。
3. この関係により、$x$ が $x + 3$ に結合され、クラス $\{0, 3\}$、$\{1, 4\}$、および $\{2, 5\}$ が得られます。したがって、$3$ クラスがあります。
:::

::: answer chk:lim-pullbacks
1. $(m, n) \in \mathbb{Z}^2$と$m \equiv n \pmod 3$のペアの2つの突起のセットです。
2. $0, 1, 2$ 上の $f$ のファイバーには $2, 2, 2$ 要素があり、$g$ のファイバーには $2, 1, 1$ 要素があります。つまり$|X \times_Z Y| = 2 \cdot 2 + 2 \cdot 1 + 2 \cdot 1 = 8$。
3. プッシュアウトは $\{1, 2, 3\}$ で、2 つのインクルージョンが含まれます。
:::

::: answer chk:lim-general
1. 頂点が $T$ の円錐は、$t_X \colon T \to X$ および $t_Y \colon T \to Y$ と $f \circ t_X = t_Y$ のペアであるため、$t_X$ によって決まります。トリプル $(X, 1_X, f)$ はコーンです。円錐 $(T, t_X, t_Y)$ は、$1_X \circ m = t_X$ のときに $m$ で因数分解するため、$m = t_X$ が唯一の因数分解であり、2 番目の方程式 $f \circ m = t_Y$ が成り立ちます。
2. 互換性のあるファミリーは、$(x_1, x_2)$ と $x_1 \in \mathbb{Z}/3$、$x_2 \in \mathbb{Z}/9$、および $x_1 = x_2 \bmod 3$ のペアです。これは $x_2$ によって決定されるため、極限には $9$ 要素があり、$\mathbb{Z}/9$ への射影は全単射になります。 $5$ のファミリーは $(5 \bmod 3^n)_n = (2, 5, 5, 5, \dots)$ です。
3. 頂点が $T$ の円錐は、すべての $g$ および $\tau$ に対して $g \cdot t(\tau) = t(\tau)$ を含むマップ $t \colon T \to X$ です。したがって、$t$ は、固定点のセット $X^G$ の値を取得し、包含 $X^G \to X$ を通じて円錐因数分解を正確に 1 つの方法で行います。 @prop:lim-set により、コリミットはすでに同値関係である $x \sim g \cdot x$ によって生成された関係による $X$ の商になります。そのクラスは軌道です。
:::

::: answer chk:lim-construction
1. 最初の積は $X \times Y$ で、オブジェクトごとに 1 つの係数です。 2 番目には、射ごとに 1 つの因子があります: $1_X$、$1_Y$、$f$、$g$、つまり $X \times Y \times Y \times Y$ です。次に$s(x, y) = (x, y, y, y)$と$t(x, y) = (x, y, f(x), g(x))$。 $y = f(x) = g(x)$ の場合は同意します。したがって、イコライザーは $(x, f(x))$ と $f(x) = g(x)$ のペアのセットであり、$f$ と $g$ のイコライザーのコピーです。
2. 最大の下限は、空集合である $(0, 1) \cap (2, 3) = \varnothing$ の内部です。最小の上限は共用体 $(0, 1) \cup (2, 3)$ であり、開いています。
3. 準同型 $\mathbb{Q} \to K$ は単射なので、$K$ には $\mathbb{Q}$ のコピーが含まれ、$n \ne 0$ には $n \cdot 1 \ne 0$ が含まれます。したがって、$K$ には $0$ の特徴があります。逆に、$K$ が特性 $0$ を持つ場合、$n \ne 0$ を持つ各 $n \cdot 1$ は可逆であり、$m/n \mapsto (m \cdot 1)(n \cdot 1)^{-1}$ は明確に定義された準同型です。
:::

::: answer chk:lim-preservation
1. いいえ。含まれるものは $n \mapsto (n, 0)$ および $n \mapsto (0, n)$ です。素の共用体 $\mathbb{Z} \sqcup \mathbb{Z}$ から $\mathbb{Z} \oplus \mathbb{Z}$ へのマップでは $(1, 1)$ が欠落しており、両方のゼロが $(0, 0)$ に送信されます。集合の余積により、このマップは全単射になります。
2. 1 点空間からのすべてのマップは連続しているため、$h \mapsto h(\ast)$ は $\operatorname{Hom}(\{\ast\}, X)$ から集合 $X$ への全単射です。連続的な $f \colon X \to Y$ の場合、マップ $f \circ h$ は $f(h(\ast))$ になるため、全単射は自然な同型写像を形成します。
3. 積は $X \times Y$ で、$2$ 要素と $G$ が最初の座標に作用します。 $1$軌道を持っています。余積は、$3$ 要素と $2$ 軌道を含む素結合です。
:::

::: answer chk:lim-filtered
1. 最初のポーズセットはフィルタリングされます。これには最大の要素 $c$、つまり終端オブジェクトが含まれます。 $a$ と $b$ には上限がないため、2 番目はそうではありません。
2. $(n, x)$ と $(n + 1, 2x)$ のペアは、射 $n \to n + 1$ と $n + 1$ の恒等式によって関連付けられます。マップ $[(n, x)] \mapsto x / 2^n$ は、$2x / 2^{n+1} = x / 2^n$ 以来、明確に定義されています。チェーンのマップは単射的であるため、@prop:lim-filtered-set、$(n, x)$、および $(m, y)$ と $n \le m$ は、$2^{m - n} x = y$ のとき、つまり $x / 2^n = y / 2^m$ のときとまったく同じクラスになります。したがって、マップは単射的です。 $a / 2^n$は$(n, a)$のイメージなのでオンです。
3. $3 \in \mathbb{Z}/8$ のクラスは、$\mathbb{Z}[1/2] / \mathbb{Z}$ の $3/8$ です。順番は$8$です。
:::

## 演習

::: solution exr:lim-grp-terminal
すべてのグループは自明なグループに対してちょうど 1 つの準同型を持ち、自明なグループはすべてのグループに対してちょうど 1 つの準同型 $e \mapsto e$ を持ちます。つまり、ターミナルとイニシャルです。

$\mathsf{Ring}$ では、リング $\mathbb{Z}$ は初期値です。準同型は $1$ を $1$ に送信する必要があるため、$n \mapsto n \cdot 1$ になります。ゼロリング $\{0\}$ は $1 = 0$ とともに終端です。 $\mathbb{Z}$ には複数の要素があるため、これらは同型ではありません。
:::

::: solution exr:lim-poset-product
投影は単調です。 $f \colon T \to P$と$g \colon T \to Q$をモノトーンとします。 $t \le t'$ は $f(t) \le f(t')$ と $g(t) \le g(t')$ を与えるため、マップ $t \mapsto (f(t), g(t))$ は単調です。これは、$\mathsf{Set}$ と同様に、2 つの投影法 $f$ および $g$ を含む唯一のマップです。それぞれ 2 つの要素を持つ 2 つの合計注文の積は合計ではありません。$(0, 1)$ と $(1, 0)$ は比較できません。
:::

::: solution exr:lim-z-equalizer
イコライザーは$\{n : 4n = 10n\} = \{n : 6n = 0\} = \{0\}$です。 $\mathsf{Ab}$ のコイコライザーは、商マップを備えた $\mathbb{Z} / \operatorname{im}(f - g) = \mathbb{Z} / 6\mathbb{Z}$ です。

各準同型 $\mathbb{Z} \to \mathbb{Z}$ は $n \mapsto a n$ であり、$a$ は $1$ のイメージです。 $n \mapsto a n$ および $n \mapsto b n$ の場合、イコライザーは $\{n : (a - b) n = 0\}$ です。 $a = b$ の場合は $\mathbb{Z}$、それ以外の場合は $\{0\}$ です。
:::

::: solution exr:lim-sets-two-three
連産品は、$5$ 要素を含む $X \sqcup Y = (X \times \{1\}) \cup (Y \times \{2\})$ です。製品は $X \times Y$ で、$6$ のペアが含まれます。 $4^5 = 1024$ マップ、$X \sqcup Y \to Z$、および $4^2 \cdot 4^3 = 1024$ マップのペアがあります。余積の普遍的性質により全単射 $\operatorname{Hom}(X \sqcup Y, Z) \to \operatorname{Hom}(X, Z) \times \operatorname{Hom}(Y, Z)$、$h \mapsto (h \circ \iota_1, h \circ \iota_2)$ が得られるため、2 つの数値は一致します。
:::

::: solution exr:lim-mono-kernel-pair
$f \circ 1_X = f \circ 1_X$以来、広場は通勤しています。これは、$f \circ a = f \circ b$ を含むすべての $a, b \colon T \to X$ に対して、$1_X \circ m = a$ および $1_X \circ m = b$ を含む $m \colon T \to X$ が 1 つだけ存在する場合のプルバックです。このような $m$ は、まさに $a = b$ のときに存在し、その後は $m = a$ になります。したがって、正方形は、$f \circ a = f \circ b$ が $a = b$ を意味するとき、つまり、$f$ が単型であるとき、まさにプルバックです。

$\mathsf{Set}$ では、$f$ のプルバック自体が $\{(x, x') : f(x) = f(x')\}$ になります。これには対角が含まれ、$f$ が単射でない場合は、$x \ne x'$ とのペアも含まれます。
:::

::: solution exr:lim-cring-coproduct
概要では。 $A \otimes_{\mathbb{Z}} B$ の乗算は、テンソル積の普遍的性質によって明確に定義され、2 回適用され、$A \otimes_{\mathbb{Z}} B$ を単位 $1 \otimes 1$ を持つ可換リングにします。 2 つのマップはリング準同型写像です。 $\varphi \colon A \to R$ と $\psi \colon B \to R$ を可換環への環準同型とする。マップ $(a, b) \mapsto \varphi(a) \psi(b)$ は各変数で加算されるため、$h(a \otimes b) = \varphi(a) \psi(b)$ との加算マップ $h$ が得られます。 $R$ は可換であるため、要素 $a \otimes b$ の積が考慮され、加法性によりすべての要素も同様に考慮されます。 $h(a \otimes 1) = \varphi(a)$、$h(1 \otimes b) = \psi(b)$を満たします。要素 $a \otimes b = (a \otimes 1)(1 \otimes b)$ がグループとして $A \otimes_{\mathbb{Z}} B$ を生成するため、これは一意です。

$\mathbb{Z}[x]$ と $\mathbb{Z}[y]$ の余積は $\mathbb{Z}[x, y]$ です。準同型 $\mathbb{Z}[x, y] \to R$ は $R$ の要素のペアであり、したがって $\mathbb{Z}[x]$ と $\mathbb{Z}[y]$ からの準同型のペアです。 $\mathbb{Z}/2$ と $\mathbb{Z}/3$ の共積はゼロ リングです。両方から準同型を受けるリングは $2 = 0$ と $3 = 0$ を持ち、したがって $1 = 3 - 2 = 0$ となり、これがゼロリングです。
:::

::: solution exr:lim-divisibility-lattice
この順序の最大の下限が最大公約数です。 $S \subseteq \mathbb{N}$ を空にしないようにします。 $S$ によって生成される $\mathbb{Z}$ のサブグループは、1 つの $d \ge 0$ に対して $d \mathbb{Z}$ です。次に、$d$ は $S$ のすべての要素を除算し、$d$ は $S$ の要素の倍数の合計になります。したがって、$S$ の各公約数は $d$ を割り、$d$ が最大の下限になります。すべての $n$ が $0$ を除算するため、空セットには最大の下限 $0$ があり、最大の要素になります。 @prop:lim-complete-lattice により、ポーズセットは完全な格子になります。

すべての素数の積は、最大公約数 $1$ です。それらの余積は最小上限です。すべての素数で割る唯一の数は $0$ であるため、余積は $0$ になります。空のファミリの積は終端オブジェクト $0$ であり、その余積は初期オブジェクト $1$ です。
:::

::: solution exr:lim-grp-coproduct
@ex:lim-coproducts により、$\mathbb{Z} \ast \mathbb{Z}$ は $a = \iota_1(1)$ および $b = \iota_2(1)$ の無料グループになります。このマップは $\mathbb{Z} \sqcup \mathbb{Z}$ の 2 つのゼロを ID $e$ に送信するため、単射的ではありません。そのイメージは、$a$ と $b$ の力のセットです。縮小された単語 $a b$ はどちらでもないため、マップは全射的ではありません。 $\mathsf{Set}$ の余積はこのマップを全単射にするため、$(U(\mathbb{Z} \ast \mathbb{Z}), U(\iota_1), U(\iota_2))$ は余積ではありません。
:::

::: solution exr:lim-wedge-pushout
$\iota_X$、$\iota_Y$ を含む素結合 $X \sqcup Y$ は、@thm:lim-top による $\mathsf{Top}$ の連産品です。 $q \colon X \sqcup Y \to X \vee Y$ を $x_0$ と $y_0$ を結合する商マップとし、$j_X = q \circ \iota_X$ と $j_Y = q \circ \iota_Y$ とします。 $q(x_0) = q(y_0)$以来、彼らはその点で同意しています。 $a \colon X \to T$、$b \colon Y \to T$は$a(x_0) = b(y_0)$と連続とします。マップ $[a, b] \colon X \sqcup Y \to T$ は連続であり、$q$ のクラス上で一定です。 G1、@thm:spq-quotient-universal により、ちょうど 1 つの連続する $m$ の $m \circ q$ として考慮されます。次に$m \circ j_X = a$と$m \circ j_Y = b$。別のそのような $m'$ は $m' \circ q = [a, b]$ を満たすため、$q$ がオンであるため、$m' = m$ になります。
:::

::: solution exr:lim-colimits-construction
$\sigma, \tau \colon \coprod_{u \colon i \to j} D(i) \to \coprod_i D(i)$ が $\sigma \circ \iota_u = \iota_i$ と $\tau \circ \iota_u = \iota_j \circ D(u)$ による $u$ の加数として与えられるとします。 $c \colon \coprod_i D(i) \to S$ を $\sigma$ と $\tau$ の等化器とし、$s_i = c \circ \iota_i$ とします。 $u \colon i \to j$の場合、
$$ s_j \circ D(u) = c \circ \tau \circ \iota_u = c \circ \sigma \circ \iota_u = s_i , $$
したがって、$(S, s)$ はココネです。 $(T, t)$ をココネとし、$h \colon \coprod_i D(i) \to T$ を $h \circ \iota_i = t_i$ との射とします。次に、$u$ ごとに $h \circ \sigma \circ \iota_u = t_i = t_j \circ D(u) = h \circ \tau \circ \iota_u$、つまり $h \circ \sigma = h \circ \tau$ になります。 $m \circ c = h$ を持つ $m \colon S \to T$ が 1 つだけあり、次に $m \circ s_i = t_i$ があります。すべての $i$ に対して $m' \circ s_i = t_i$ の場合、余積の性質により $m' \circ c = h$ となり、$c$ は準同型であるため、$m' = m$ となります。

$\mathsf{Set}$ では、余積は $(i, x)$ のペアのセットであり、コイコライザーは $\sigma(u, x) = (i, x)$ を $\tau(u, x) = (j, D(u)(x))$ に結合します。これが@prop:lim-setの関係です。
:::

::: solution exr:lim-hom-colimits
ダイアグラム $i \mapsto \operatorname{Hom}(D(i), X)$ の形状は $J^{\mathrm{op}}$ です。射 $u \colon i \to j$ は、$\operatorname{Hom}(D(j), X)$ から $\operatorname{Hom}(D(i), X)$ へのマップ $h \mapsto h \circ D(u)$ を与えます。 @prop:lim-set によると、その制限は、各 $u$ の $h_j \circ D(u) = h_i$ を含むファミリー $(h_i)$ のセットです。このようなファミリーは、$D$ を頂点とし、$X$ を超えるココネです。コリミットの特性により、正確に 1 つの $h \colon S \to X$ に対しては $(h \circ s_i)_i$ になります。したがって、地図は全単射です。 @thm:lim-hom-preserves の証明と同様に、全単射は円錐の同型写像であるため、マップ $h \mapsto h \circ s_i$ を持つ $\operatorname{Hom}(S, X)$ が限界となります。 $\mathcal{C}$ のコリミットは $\mathcal{C}^{\mathrm{op}}$ のリミットであるため、$\operatorname{Hom}(-, X)$ はコリミットをリミットに送信します。

$\mathsf{Grp}$ 内の $f, g \colon A \to B$ の等化器 $q \colon B \to Q$ の場合、準同型 $Q \to X$ は、$h \mapsto h \circ q$ により、準同型 $k \colon B \to X$ と $k \circ f = k \circ g$ と一致します。
:::

::: solution exr:lim-pushout-pasting
*ステートメント* @prop:lim-pasting の図では、両方の四角形が可換で、左側の四角形がプッシュアウトであると仮定します。この場合、外側の長方形がプッシュアウトであるときと同じように、右側の正方形はプッシュアウトになります。

*証明* $\mathcal{C}^{\mathrm{op}}$ では矢印が回転し、図はソースの隅にある $F$ と並んだ 2 つの正方形になります。 $\mathcal{C}$ の左マスは $\mathcal{C}^{\mathrm{op}}$ の右マスとなり、$\mathcal{C}$ のプッシュアウトは $\mathcal{C}^{\mathrm{op}}$ ではプルバックになります。したがって、ステートメントは $\mathcal{C}^{\mathrm{op}}$ の @prop:lim-pasting であり、@thm:cat-duality によって成立します。

*接着。* $P = B \sqcup_A C$ を $A \to B$ と $A \to C$ のプッシュアウトとし、$Q = P \sqcup_C E$ を $C \to P$ と $C \to E$ のプッシュアウトとします。 2 つの四角形は上記のような図を形成し、左側の四角形はプッシュアウトになります。右側の正方形はプッシュアウトなので、外側の長方形は 1 つです。したがって、$Q$ は、$A \to B$ と複合 $A \to C \to E$、つまり $Q \cong B \sqcup_A E$ のプッシュアウトです。
:::

::: solution exr:lim-filtered-groups
1. $(k, u, v)$ と $(k', u', v')$ を 2 つの選択肢とします。 @lem:lim-finite-cocone により、$i$、$j$、$k$、$k'$ と 4 つの射の有限図は、$a \colon k \to m$ と $a' \colon k' \to m$、$a \circ u = a' \circ u'$ と $a \circ v = a' \circ v'$ でココネを持ちます。次に、$D(a)$ は $D(u)(x) D(v)(y)$ を $D(a u)(x) D(a v)(y)$ に送信し、$D(a')$ は $D(u')(x) D(v')(y)$ を同じ要素に送信します。したがって、2 つのクラスは同等です。 $[i, x]$ の別の代表 $(i', x')$ には、一部の $w \colon i \to l$ および $w' \colon i' \to l$ に対して $D(w)(x) = D(w')(x')$ があり、$w$ および $w'$ を介して合成された $l$ および $j$ 以降のオブジェクトで積を計算できます。そのため、法律はしっかりと定められています。条件 2 により、3 つの要素はいずれも 1 つの $D(k)$ に代表を持ち、そこでの法則はグループ $D(k)$ になります。したがって、恒等式 $[i, e]$ とその逆 $[i, x^{-1}]$ と結合します。
2. 各 $s_i$ は準同型です。$k = i$ と $u = v = 1_i$ を考えてください。 $t_i \colon D(i) \to H$ を準同型写像のココネ、$h([i, x]) = t_i(x)$ を集合の写像とする。それから
$$ h([i, x] \cdot [j, y]) = t_k(D(u)(x)) \, t_k(D(v)(y)) = t_i(x) \, t_j(y) , $$
したがって、$h$ は準同型です。これはセットのマップとして一意であるため、一意です。作成のために、@prop:lim-grp-creates の証明と同様に、集合の別のコリミット上のグループ構造が $S$ から転送されます。集合の極限である群のココネ $(T, t)$ は、$m$ と $m \circ s_i = t_i$ による集合 $S$ と同型であり、上記の計算は $m$ が準同型であることを示しています。したがって、$(T, t)$ は $\mathsf{Grp}$ のコリミットであり、関手はフィルターされたコリミットを反映します。
3. アーベル群の連鎖の結合の 2 つの要素は、連鎖の 1 つのグループに存在し、そこで相互に変換されます。マップ $x \mapsto 2x$ を持つ有限群のチェーン $\mathbb{Z}/2 \subseteq \mathbb{Z}/4 \subseteq \mathbb{Z}/8 \subseteq \cdots$ は、その限界として無限 Prüfer 群を持ちます。
:::

::: solution exr:lim-fields-square
準同型 $\mathbb{F}_4 \to \mathbb{F}_4$ は $\mathbb{F}_2$ を固定し、$x^2 + x + 1$ のルート $\omega$ をルート $\omega$ または $\omega^2$ に送ります。つまり、$2$ の準同型、恒等式、そして $x \mapsto x^2$ が存在します。

$(P, p_1, p_2)$ を $\mathbb{F}_4$ とそれ自体の積とする。この場合、$p_1 \colon P \to \mathbb{F}_4$ は単射なので、$P$ は $\mathbb{F}_4$ の部分体、つまり $\mathbb{F}_2$ または $\mathbb{F}_4$ と同型になります。積の性質上、準同型写像 $\mathbb{F}_4 \to P$ は準同型写像 $\mathbb{F}_4 \to \mathbb{F}_4$ のペアと一致し、そのようなペアは $4$ 個存在します。ただし、$\mathbb{F}_4 \to \mathbb{F}_2$ の準同型は存在せず、$2$ の準同型 $\mathbb{F}_4 \to \mathbb{F}_4$ のみが存在します。これは矛盾です。

@prop:lim-fieldsの証明で特性を比較します。ここで、両方の因子が特性 $2$ を持っているため、特性 $2$ の体は両方への射を持つ可能性があり、代わりに射をカウントする必要があります。
:::

::: solution exr:lim-kan
1. $f \colon T \to T'$ の場合、$\Delta f$ の各 $i$ にコンポーネント $f$ を持たせます。その自然性の四角には $1_{T'} \circ f = f \circ 1_T$ と表示されます。関手の法則はコンポーネントごとに保持されます。自然な変換 $\Delta T \Rightarrow D$ は、@sec:lim-general のように円錐である $D(u) \circ t_i = t_j \circ 1_T$ を含むファミリー $t_i \colon T \to D(i)$ です。
2. $\alpha \colon D \Rightarrow D'$ の場合、$D'(u) \circ \alpha_i \circ p_i = \alpha_j \circ D(u) \circ p_i = \alpha_j \circ p_j$ 以降、射 $\alpha_i \circ p_i$ は $D'$ 上で円錐を形成します。 $\lim \alpha$ を $\lim D'$ による 1 つの因数分解とします。関手の法則は因数分解の一意性から得られます。全単射は $h \colon T \to \lim D$ をコーン $(p_i \circ h)_i$ に送信します。 $g \colon T' \to T$ の場合は $h \circ g$ を $(p_i \circ h \circ g)_i$ に送信し、$\alpha$ の場合は $\lim \alpha \circ h$ を $(\alpha_i \circ p_i \circ h)_i$ に送信します。これらは円錐上での $g$ と $\alpha$ のアクションなので、全単射は自然です。
3. 2 つのオブジェクトを持つ離散カテゴリの場合、関手は $(A, B)$ から $A \times B$ へのセットのペアと、$(f, g)$ から $f \times g$ へのマップのペアを送信します。並列ペアの場合、$f, g \colon X \to Y$ をイコライザー $\{x : f(x) = g(x)\}$ に送信し、射 $(\alpha_0, \alpha_1)$ をイコライザーの $\alpha_0$ の制限に送信します。
:::

::: solution exr:lim-compactly-generated
概要では。

1. $(S, s)$ をコンパクトに生成された空間 $D(i)$ の $\mathsf{Top}$ のコリミットとし、$A \subseteq S$ が各 $u \colon K \to S$ に対して閉じた $u^{-1}(A)$ を持つようにします。 $v \colon K \to D(i)$ の場合、セット $v^{-1}(s_i^{-1}(A)) = (s_i \circ v)^{-1}(A)$ は閉じられます。 $D(i)$ はコンパクトに生成されるため、最終的なトポロジーでは $s_i^{-1}(A)$ が閉じられ、$A$ が閉じられます。したがって、$S$ はコンパクトに生成され、完全なサブカテゴリ $\mathsf{CG}$ のコリミットになります。
2. $kX$ の閉じた集合は、逆イメージであるため、有限和集合とすべての交差の下で閉じられ、したがって $kX$ は空間になります。 $X$ の閉集合は $kX$ で閉じているため、恒等式 $kX \to X$ は連続です。定義上、マップ $u \colon K \to X$ は $kX$ に連続します。したがって、コンパクト ハウスドルフ空間から $X$ および $kX$ へのマップは同じであり、$kX$ はコンパクトに生成されます。コンパクトに生成された $T$ と連続した $f \colon T \to X$ の場合、$A$ を $kX$ で閉じます。各 $u \colon K \to T$ について、マップ $f \circ u$ は $K$ から $X$ に移行するため、$u^{-1}(f^{-1}(A))$ は閉じられ、$f^{-1}(A)$ は $T$ で閉じられます。
3. $\mathsf{Top}$における極限を$(L, p)$とする。 $kL$ から $p_i$ のマップは連続しているため、$\mathsf{CG}$ では円錐を形成します。コンパクトに生成された $T$ からの円錐は、1 つの連続する $m$ によって $L$ を経由し、パート 2 によって $kL$ に連続します。これは、$\mathsf{Top}$ で一意であるため、一意です。
:::

::: solution exr:lim-coeq-compute
1. リレーションは、$0 \sim 1$、$1 \sim 2$、$2 \sim 0$、$3 \sim 5$、および $4 \sim 6$ を接着します。クラスは$\{0, 1, 2\}$、$\{3, 5\}$、$\{4, 6\}$、$\{7\}$なので、$4$クラスがあります。 `Coequalizer` はクラス番号 $(0, 0, 0, 1, 2, 1, 2, 3)$ を返します。
2. $B$ のポイントには $b$、$C$ のポイントには $c_0, c_1, c_2$ と書き込みます。 $A$ の要素 $0$ は $b$ を $c_0$ に接着し、$1$ は $b$ を $c_2$ に接着します。したがって、クラスは $\{b, c_0, c_2\}$ と $\{c_1\}$ で、`Pushout` は $2$ クラスを検索します。
3. 各ペアはクラスの数を最大 1 つ減らすため、$5$ ペアは少なくとも $8 - 5 = 3$ クラスを残します。正確に $3$ の場合、各ペアは 2 つの異なるクラスに参加する必要があります。テーブル $g = (1, 2, 5, 6, 7)$ は機能し、クラス $\{0, 1, 2, 5\}$、$\{3, 6\}$、および $\{4, 7\}$ を与えます。
:::

::: solution exr:lim-lean-terminal
射は終端オブジェクトへの射であり、両方の合成は終端オブジェクトへの射であるため、`hom_ext` はそれらが恒等式に等しいことを証明します。

```lean
import Mathlib.CategoryTheory.Limits.Shapes.IsTerminal
open CategoryTheory Limits

example {C : Type*} [Category C] {T T' : C} (hT : IsTerminal T) (hT' : IsTerminal T') : T ≅ T' where
  hom := hT'.from T
  inv := hT.from T'
  hom_inv_id := hT.hom_ext _ _
  inv_hom_id := hT'.hom_ext _ _

example {C : Type*} [Category C] {T T' : C} (hT : IsTerminal T) (hT' : IsTerminal T') : T ≅ T' :=
  hT.uniqueUpToIso hT'
```

フィールド `hom_inv_id` は、`hom ≫ inv = 𝟙 T`、つまり @prop:lim-terminal-unique の引数である終端オブジェクト $T$ への 2 つの射 $T \to T$ を要求します。
:::
