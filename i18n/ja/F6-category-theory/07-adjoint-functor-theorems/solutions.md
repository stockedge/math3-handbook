---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:aft-question
1. $\mathsf{Ord}^{\mathrm{op}}$ の制限は $\mathsf{Ord}$ の最小上限であるため、制限は $\omega$ になります。その脚は、$2, 5, \omega \le \omega$ 以降に存在する $\mathsf{Ord}^{\mathrm{op}}$ の射 $\omega \to 2$、$\omega \to 5$、および $\omega \to \omega$ です。 3本目の脚がアイデンティティです。
2. まさに $j \le k$ のとき、射 $k \to j$ が存在します。したがって、$n$ はすべてのオブジェクトへの射を持ち、初期であり、$0$ はすべてのオブジェクトから射を受け取り、終端です。
3. 画像内のファミリー $(f(a_i))$ の場合、$f$ は最小上限を保持するため、$\bigvee_i f(a_i) = f(\bigvee_i a_i)$ になります。したがって、最小の上限は画像内にあります。
:::

::: answer chk:aft-initial
1. セット $\{2, 3\}$ は弱初期値ではありません。$1$ は、$2$ と $3$ のどちらの倍数でもありません。セット $\{1\}$ は弱い初期値であり、$1$ は初期オブジェクトです。
2. はい、$(\mathbb{Z}/6, 1)$ が初期値なので。集合 $\{(\mathbb{Z}/2, 1), (\mathbb{Z}/3, 1)\}$ は弱初期ではありません。準同型 $\mathbb{Z}/2 \to \mathbb{Z}/6$ は、$1$ を最大 $2$ の次数の要素に送信します。したがって、$1$ には送信されません。同様に、準同型なし $\mathbb{Z}/3 \to \mathbb{Z}/6$ は $1$ を $1$ に送信します。
3. この図には、$P$ とセット $\mathcal{C}(P, P)$ の矢印の 2 つのオブジェクトがあります。 $\mathcal{C}$ は局所的に小さいため、これはセットです。
:::

::: answer chk:aft-general
1. 2 つのオブジェクトは $(\mathbb{Z}, a \mapsto 1)$ と $(\mathbb{Z}/2, a \mapsto 1)$ です。リダクション $\mathbb{Z} \to \mathbb{Z}/2$ は $1$ を $1$ に送信するため、これらの間の射となります。
2. $(0 \downarrow G) = \{0, 1\}$、$(1 \downarrow G) = \{1\}$、$(2 \downarrow G) = \{1\}$。それらの最小要素は、$F(0) = 0$、$F(1) = 1$、および $F(2) = 1$ になります。確かに、$x \le G(y)$のときはまさに$F(x) \le y$。
3. @lem:aft-comma-complete の証明により、$(X \downarrow G)$ の極限は、基になるオブジェクトの $\mathcal{D}$ の極限であり、$X$ からの射は $G(A_i)$ の極限によって与えられます。
:::

::: answer chk:aft-free-groups
1. @prop:aft-size-bound により、$\langle T \rangle$ は有限または可算無限になります。 $\mathbb{Z}/2$ では $\langle 1 \rangle = \mathbb{Z}/2$、$\mathbb{Z}$ では $\langle 1 \rangle = \mathbb{Z}$ という両方が発生します。
2. これらのペアは適切なクラスを形成します。各セット $x$ では、1 つの要素を持つグループ $\{x\}$ がその 1 つです。 @thm:aft-general には、ソリューション セットによってインデックス付けされた積を証明するため、セットが必要です。
3. ペアは、その 2 つの値が異なり、どちらもゼロではない場合に、正確に $\mathbb{Z}/2 \times \mathbb{Z}/2$ を生成します。 $3 \cdot 2 = 6$ のようなマップがあります。
:::

::: answer chk:aft-stone-cech
1. $L$ を $[0, 1]$ とし、点 $0$ を 2 倍にして $0'$ および $0''$ とし、$0$ の各コピーの近傍を $[0, 1]$ のように形成します。コンパクトですが$0'$と$0''$は分離できません。 $f, g \colon [0, 1] \to L$ を ID とし、$f(0) = 0'$ および $g(0) = 0''$ とします。彼らのイコライザーは$(0, 1]$ですが、これは閉じられておらず、コンパクトでもありません。
2. $D = \mathbb{N}$ の場合、境界は $|\beta \mathbb{N}| \le 2^{2^{\aleph_0}}$ です。限界は達成されていますが、これを証明するにはさらなる作業が必要です。
3. シェルピンスキー空間からハウスドルフ空間への連続写像 $f$ は一定です。 $f(0)$ を含む各開いたセットは、$0$ を含む開いたセットに戻ります。そのようなセットはスペース全体だけです。したがって、ハウスドルフ空間は $T_1$ であるため、$f(0)$ を含む各開集合には、$f(1)$ および $f(1) = f(0)$ も含まれます。つまり、$\beta X$がポイントになります。
:::

::: answer chk:aft-special
1. $\mathbb{Z}/6$ のサブグループは $0$、$\langle 3 \rangle$、$\langle 2 \rangle$、および $\mathbb{Z}/6$ であるため、$4$ サブオブジェクトがあります。
2. いいえ。$\mathbb{Z}$ には次数 $2$ の要素がないため、各準同型 $\mathbb{Z}/2 \to \mathbb{Z}$ はゼロです。したがって、ゼロ マップからアイデンティティを分離する $h \colon \mathbb{Z}/2 \to \mathbb{Z}$ はありません。
3. $\mathcal{A}$ は強力であるため、インデックス セット $I$ がセットになります。この図にはオブジェクト $A_i$ および $P$ と矢印 $m_i$ があるため、小さなカテゴリによってインデックスが付けられます。
:::

::: answer chk:aft-representable
1. 普遍元 $1$ を持つグループ $\mathbb{Z}/2$: 準同型 $\mathbb{Z}/2 \to G$ は、$a^2 = 1$ を持つ元 $a$ です。
2. はい。マップ $\{0, 1\} \to X$ は点のペアなので、当然 $X$ では $X \times X \cong \mathsf{Set}(\{0, 1\}, X)$ になります。セット $\{0, 1\}$ はそれを表し、@thm:lim-hom-preserves による制限を保持します。
3. 製品を保存するものではありません。 $\mathbb{Z}/2 \times \mathbb{Z}/2$ では、要素 $(1, 0)$ は次数 $2$ を持ちますが、次数 $2$ の要素のペアではありません。
:::

## 演習

::: solution exr:aft-grp-weakly-initial
$f \colon \{a\} \to H$を$f(a) = h$にしましょう。サブグループ $\langle h \rangle$ は巡回であるため、$\mathbb{Z}/n$ から、または $\mathbb{Z}$ から $\varphi(1) = h$ を伴う $\langle h \rangle$ への同型写像 $\varphi$ が存在します。次に、$f$ は $a \mapsto 1$ として考慮され、その後に $\varphi$ が続き、$H$ に含められます。ペアは可算集合を形成するため、解集合となります。ペア $(\mathbb{Z}, 1)$ は初期値です。各 $(H, h)$ について、準同型 $k \mapsto h^k$ は $1 \mapsto h$ を持つ唯一のものです。
:::

::: solution exr:aft-subobjects-count
$\mathbb{Z}/12$ のサブオブジェクトはそのサブグループです。巡回群にはその次数の約数ごとに 1 つのサブグループがあるため、次数 $1, 2, 3, 4, 6, 12$ のサブグループである $6$ が存在します。

$2$ 点を持つ不連続空間 $X$ の場合、サブオブジェクトは不連続な部分空間トポロジを含むトポロジを持つサブセット $A$ です。空のセットには $1$ トポロジがあり、各 $2$ シングルトンには $1$ があり、$X$ 自体には $4$ (非離散トポロジ、離散トポロジ、および 2 つのシェルピンスキー トポロジ) があります。したがって、$7$ サブオブジェクトがあります。
:::

::: solution exr:aft-interval-coseparator
$h(z) = (1 + \operatorname{Re} z)/2$ にしましょう。次に$h(1) = 1$と$h(i) = 1/2$。 2 番目の部分では、$f, g \colon \{\ast\} \to [0, 1]$ が値 $0$ と $1$ を取るようにします。 $[0, 1]$ が接続されているため、連続する $h \colon [0, 1] \to \{0, 1\}$ は一定です。したがって、$h \circ f = h \circ g$ および $\{0, 1\}$ は共分離器ではありません。
:::

::: solution exr:aft-complete-lattice
マップ $G$ は最大の下限を保持します。つまり、$0 \in A$ と $0 \in B$ が一致するときの $G(A \cap B) = 1$ と、空の出会い $\{0, 1\}$ が $P$ の頂点である $1$ に行くときです。その左随伴は $F(0) = \varnothing$ と $F(1) = \{0\}$ で、コンマ カテゴリの最小セット: $1 \le G(A)$ のときは $\{0\} \subseteq A$ になります。

マップ $G'$ はそれらを保存しません: $G'(\{0\} \cap \{1\}) = G'(\varnothing) = 0$ ではなく、$G'(\{0\}) = G'(\{1\}) = 1$。 $x = 1$ の @alg:aft-poset では、カンマ カテゴリは空ではないサブセットのセットです。その最大の下限は $\varnothing$ であり、ステップ 4 は $1 \not\le G'(\varnothing)$ 以降停止します。
:::

::: solution exr:aft-initial-limit
$1_{\mathcal{C}}$ 上のコーン $(L, p)$ には、各 $X$ にレッグ $p_X \colon L \to X$ があり、各 $f \colon Y \to X$ に $f \circ p_Y = p_X$ があります。

$I$ を初期値とし、$p_X$ を一意射 $I \to X$ とする。錐体条件は一意性により成立する。 $(T, t)$ を円錐とします。 $p_X \colon I \to X$ の円錐条件は $p_X \circ t_I = t_X$ を与えるため、$t_I$ は円錐の射です。 $u \colon T \to I$ が別の場合は、$p_I = 1_I$ なので、$u = p_I \circ u = t_I$ になります。したがって、$(I, p)$ が限界です。

逆に、$(L, p)$ を限界とします。 $f = p_X \colon L \to X$ のコーン条件は、すべての $X$ に対して $p_X \circ p_L = p_X$ を与えます。したがって、$p_L$ と $1_L$ は両方とも、$(L, p)$ からそれ自体への円錐の射、および $p_L = 1_L$ です。ここで、$f \colon L \to X$ を任意の射とします。コーン条件は $f = f \circ p_L = p_X$ になります。したがって、$p_X$ は唯一の射 $L \to X$ であり、$L$ が初期値です。
:::

::: solution exr:aft-free-ring
$\kappa = \max(|T|, \aleph_0)$ にしましょう。 $T$ によって生成されるサブリングの各要素は、項 $\pm t_1 \cdots t_n$ と $t_i \in T$ の有限和です。 @prop:aft-size-bound と同様に、そのような項は最大で $\kappa$ 個あり、@thm:crd-hessenberg および @thm:crd-union-bound によるそれらの有限和は最大で $\kappa$ 個存在します。

カテゴリ $\mathsf{CRing}$ が完成しました。積は各座標で取得され、$f, g \colon R \to R'$ のイコライザーはサブリング $\{ r : f(r) = g(r) \}$ です。忘却関手はこれらの積とイコライザーを保存するため、すべての制限が保存されます。マップ $S \to R$ は、その画像によって生成されたサブリングを因数分解し、サイズ $\max(|S|, \aleph_0)$ のセットのサブセット上のリングが解セットを与えます。したがって、忘却関手には左随伴結合があります。 @thm:adj-uniqueにより、$S$を同じ普遍的性質を持つ多項式環$\mathbb{Z}[S]$に送ります。
:::

::: solution exr:aft-monoid-complete
集合 $I$ によってインデックス付けされたオブジェクト $\ast$ のコピーの積は、$i \in I$ に対する射影 $p_i$ をもつ射集合 $M$ であり、$m \mapsto (p_i \circ m)_i$ は全単射 $M \to M^I$ になります。 $|M| \ge 2$ および $|I| = 2$ を含む有限 $M$ の場合、これは $|M| = |M|^2$ になりますが、これは失敗します。無限の $M$ および $|I| = |M|$ の場合、$|M| = |M|^{|M|} \ge 2^{|M|}$ が得られ、これは @thm:cantor-power-set と矛盾します。いずれにしても、$M$ は小型で予約注文ではないため、@thm:aft-freyd-preorder が予測するように、$M$ は完成していません。
:::

::: solution exr:aft-ab-solution-set
$\Sigma$ の一部のペアは、$(\mathbb{Z}, a \mapsto 1)$ のコピー $(H_0, f_0)$ であり、$\mathbb{Z}$ の要素が全単射によって $\mathbb{N}$ に移動されています。 $(H_0, f_0)$ における $p(a)$ のコンポーネントは無限の次数を持ちます。したがって、$p(a)$ は無限の順序を持​​ち、$n \mapsto n \, p(a)$ は同型 $\mathbb{Z} \to \langle p(a) \rangle$ です。 $(\mathbb{Z}, 1)$ は 1 つの要素上の自由アーベル群であるため、これは @thm:adj-unique と一致します。
:::

::: solution exr:aft-chaus-epi
$f$ がオンになっていないと仮定し、$y \in L \setminus f(K)$ とします。セットの$f(K)$はコンパクトなのでクローズド(@thm:tcpt-compact-closed)となります。 $L$ は正規であるため、Urysohn 補題は $f(K)$ および $h(y) = 1$ 上の $h = 0$ を含む $h \colon L \to [0, 1]$ を与えます。 $k$ を定数マップ $0$ とします。そうすると、$h \circ f = k \circ f$ですが、$h \ne k$という矛盾です。
:::

::: solution exr:aft-commuting-pairs
関係 $ab = ba$ は、各因子またはグループ全体で成り立つのとまったく同じように、積またはサブグループでも成り立ちます。したがって、$H$ は積とイコライザーを保持し、すべての制限を保持します。ペア $(a, b)$ は可算サブグループ $\langle a, b \rangle$ 内にあるため、$\mathbb{N}$ のサブセット上のグループ内の可換ペアは @thm:aft-representable のセットを与えます。したがって、$H$ は表現可能です。代表的なグループは汎用要素 $(e_1, e_2)$ を持つ $\mathbb{Z}^2$ です。$a$ と $b$ を交換する場合、マップ $(m, n) \mapsto a^m b^n$ は $e_1 \mapsto a$ と $e_2 \mapsto b$ との唯一の準同型です。
:::

::: solution exr:aft-weakly-terminal
集合 $W$ は、$\mathcal{C}^{\mathrm{op}}$ で弱初期である場合、$\mathcal{C}$ で弱終端となり、$\mathcal{C}^{\mathrm{op}}$ が完了する場合、$\mathcal{C}$ は共完全になります。したがって、$\mathcal{C}^{\mathrm{op}}$ に対する @thm:aft-initial は二重ステートメントを与えます。 @thm:aft-general の双対は次のようになります。$\mathcal{C}$ を余完全、$F \colon \mathcal{C} \to \mathcal{D}$ を関手とします。次に、$F$ がコリミットを保持し、$\mathcal{D}$ の各オブジェクト $Y$ が、各 $g \colon F(X) \to Y$ を $g = g_i \circ F(h)$ として因数分解する射のセット $g_i \colon F(A_i) \to Y$ を持つとき、$F$ は正確に右随伴を持ちます。

$U \colon \mathsf{Top} \to \mathsf{Set}$ の場合、$\mathsf{Top}$ は共完全であり、$U$ は @thm:lim-top による共制限を保持します。 $g \colon U(X) \to S$にしましょう。 $g(X)$ に $g$ の最終的なトポロジを与えます。この場合、$g$ は、包含 $g(X) \to S$ が後に続く連続マップ $X \to g(X)$ です。したがって、$S$ のサブセット上のスペースは、それらを含めて双対解セットを形成します。非離散空間への各マップは連続しているため、右側のアジョイントは非離散トポロジで $S$ を $S$ に送信します。
:::

::: solution exr:aft-small-cocomplete
$\mathcal{C}$ が小さくて共完全である場合、$\mathcal{C}^{\mathrm{op}}$ は小さくて完全であるため、@thm:aft-freyd-preorder による事前注文になります。それから$\mathcal{C}$は予約注文です。

小規模な完全またはココンプリート カテゴリは予約注文です。事前注文では、限界は最大の下限であり、コリミットは最小の上限です。各サブセットに最大の下限がある場合、$S$ の上限の最大下限は $S$ の最小上限となり、その逆も同様になります。したがって完全と共完全は一致します。同型オブジェクトを特定して、@prop:lim-complete-lattice による完全な格子である同等のポーズセットを取得します。
:::

::: solution exr:aft-haus-reflective
@prop:aft-compact-complete の証明のように、ハウスドルフ空間の積はハウスドルフであり、ハウスドルフ空間の部分空間はハウスドルフです。したがって、ハウスドルフ空間の $\mathsf{Top}$ の積とイコライザーは $\mathsf{Haus}$ にあります。 @thm:lim-products-equalizers までに、$\mathsf{Haus}$ は完了し、包含により制限が維持されます。 $f \colon X \to Y$ を部分空間トポロジの $f(X)$ を介してハウスドルフ空間因数分解し、最大 $|X|$ 点を持つハウスドルフ空間にマッピングします。したがって、$X$ のサブセット上のハウスドルフ空間は解セットを与え、@thm:aft-general が適用されます。

2 つの起点 $0'$ と $0''$ を持つライン $L$ については、$q \colon L \to \mathbb{R}$ でそれらを識別させます。 $f \colon L \to Y$ を $Y$ ハウスドルフにしましょう。シーケンス $1/n$ は $0'$ と $0''$ の両方に収束するため、$f(1/n)$ は $f(0')$ と $f(0'')$ に収束します。制限はハウスドルフ空間内で一意であるため、ちょうど 1 つのマップ $\bar f$ に対して $f(0') = f(0'')$ および $f = \bar f \circ q$ になります。マップ $q$ は商マップであるため、$\bar f$ は連続です。したがって、$L$ の反射は $\mathbb{R}$ になります。
:::

::: solution exr:aft-ab-coseparator
$a$ にオーダー $n$ がある場合、$a$ を $1/n$ に送信します。 $a$ の次数が無限の場合は、$a$ を $1/2$ に送信します。これにより、$\varphi \colon \langle a \rangle \to \mathbb{Q}/\mathbb{Z}$ と $\varphi(a) \ne 0$ が得られます。サブグループ $B \supseteq \langle a \rangle$ のペア $(B, \psi)$ と $\varphi$ の拡張子 $\psi$ を拡張子順に考えてみましょう。チェーンには上限として和集合があるため、Zorn の補題は最大ペア $(B, \psi)$ を与えます。

$x \in A \setminus B$ だとします。 $B$ に $k \ge 1$ を持つ $k x$ が複数存在しない場合は、$\psi$ を $\psi(b + kx) = \psi(b)$ だけ拡張します。それ以外の場合は、$n x \in B$ で $n \ge 1$ を最小にし、$n c = \psi(n x)$ で $c$ を選択し、$\psi(b + kx) = \psi(b) + k c$ を置きます。 $b + kx = b' + k'x$ の場合は $(k - k') x \in B$、つまり $n$ は $k - k'$ を割ります。次に $\psi(b' - b) = \psi((k - k') x) = ((k - k')/n) \, n c = (k - k') c$ なので、拡張子は明確に定義されています。どちらの場合も最大性と矛盾するため、$B = A$ になります。

ここで、$f \ne g \colon X \to A$ を $a = f(y) - g(y) \ne 0$ とします。 $\varphi$の拡張子$\psi$は$\psi(f(y)) - \psi(g(y)) = \psi(a) \ne 0$となります。したがって、$\mathbb{Q}/\mathbb{Z}$ は余セパレータです。カテゴリ $\mathsf{Ab}$ は完全であり、サブオブジェクトがサブグループであるため強力であり、忘却関手は制限を保持します。したがって、@thm:aft-special は左随伴を与えます。
:::

::: solution exr:aft-cocomplete
関手のダイアグラム上の円錐は、各 $j$ に 1 つずつある円錐のファミリーであるため、$\mathcal{A}^J$ の制限は $J$ の各オブジェクトで計算されます。これで$\mathcal{A}^J$は完成です。各 $j$ の $\Delta(L)(j) = L$ なので、$\Delta$ は制限値のファミリーに制限値を送信するため、制限値が保持されます。 @thm:aft-special により、$\Delta$ は左随伴 $\operatorname{colim}$ を持ちます。全単射 $\mathcal{A}(\operatorname{colim} D, X) \cong \mathcal{A}^J(D, \Delta X)$ は、$\operatorname{colim} D$ が $D$ の限界であることを示します。したがって、$\mathcal{A}$ は共完全です。

$\mathsf{CHaus}$ の場合、コセパレーター $[0, 1]$ を使用すると、すべてのコリミットが存在します。セット $I$ によってインデックス付けされた点の余積は、オブジェクト $K$ と $\mathsf{CHaus}(K, Y) \cong Y^I$ です。マップ $I \to Y$ は、離散空間 $I$ からの連続マップであるため、$K = \beta I$ になります。無限 $I$ の場合、これは $\mathsf{Top}$ の共積 $I$ ではなく、コンパクトではありません。
:::

::: solution exr:aft-regular-open
$C_n = \{x : x_n = 1\}$ にしましょう。基本的な開集合は有限の多くの座標を固定するため、集合 $C_n$ とその補集合の有限交差になります。これらはそれぞれクローペンであり、非常に規則的です。 $\operatorname{RO}(C)$ では、2 つの通常のオープン セットの会合はそれらの共通部分であり、クローペン セットの補数はそのセットの補数です。したがって、それぞれの基本的な開集合は、$C_n$ によって生成された完全な部分代数の中にあります。通常の開集合 $V$ は、その内部の基本開集合の和集合であり、したがって、それはそれらの結合、つまりこの和集合の閉包の内部になります。したがって、$C_n$ が生成されます。

基本開集合は数え切れないほどあり、各通常開集合はその中の基本開集合によって決定されます。つまり、$|\operatorname{RO}(C)| \le 2^{\aleph_0}$。もう一方の範囲では、$D_n$ を $x$ と $x_0 = \dots = x_{n-1} = 0$ および $x_n = 1$ の基本開集合とします。これらのセットは閉じていて、ペアごとに素です。 $A \subseteq \mathbb{N}$ の場合、$V_A$ を $D_n$ と $n \in A$ の結合とします。 $D_m$ は開いていて他の $D_n$ から切り離されているため、$V_A \cap D_m$ は $m \in A$ の場合は $D_m$ で、それ以外の場合は空です。したがって、$A \mapsto V_A$ は 1 対 1 であり、$|\operatorname{RO}(C)| = 2^{\aleph_0}$ です。

$\mathbb{N}$ 上の自由な完全なブール代数は、@sec:aft-question と同様に $\operatorname{RO}(C)$ にマッピングされるため、少なくとも $2^{\aleph_0}$ 要素を持つことになります。これは矛盾ではありません。 @thm:aft-gaifman-hales は、可算的に生成されたあらゆるサイズの完全なブール代数を提供し、無料のものはそれらすべてにマッピングされます。
:::

::: solution exr:aft-compute
1. 除数は、$Q$ の場合は $1, 2, 3, 4, 6, 12$、$P$ の場合は $1, 2, 3, 6$ です。マップは$G = (1, 2, 3, 2, 6, 6)$です。割り算による最大の下限は最大公約数、$\gcd(\gcd(a, b), 6) = \gcd(\gcd(a, 6), \gcd(b, 6))$ です。空の最大下限 $12$ は、$P$ の頂点である $6$ になります。したがって、`PreservesMeets` は true を返します。プログラムは、このリストのインデックス $0, 1, \dots$ によってポーズセットの要素を格納するため、$G$ を $(0, 1, 2, 1, 3, 3)$ として保持します。
2. $x \mid 6$ の場合、$x$ が $y$ を除算するのとまったく同じように、$x$ は $\gcd(y, 6)$ を除算します。したがって、$x$ のカンマ カテゴリは、$Q$ 内の $x$ の倍数のセットであり、その最大の下限は $x$ です。したがって、$F(x) = x$、$P$ を $Q$ に含めます。プログラムのインデックスでは、`LeftAdjoint` と `galois.LeftAdjoint` の両方が $(0, 1, 2, 4)$ を返します。
3. 最初のリストには、$S_4$ の巡回部分群 $17$ が含まれています。これは、自明な群、$2$ 次数の $9$、次数 $3$ の $4$、および $4$ 次数の $3$ です。 2 番目のリストには、それぞれ 2 つの要素によって生成されるため、$S_4$ のすべての $30$ サブグループが含まれます。 $576$ マップのうち、$216$ は $S_4$ を生成します。
:::

::: solution exr:aft-lean
最初のステートメントは、一般的な随伴関手定理です。 2 つ目はその逆で、ユニットを 1 つの要素を含むソリューション セットとして受け取ります。

```lean
import Mathlib.CategoryTheory.Adjunction.AdjointFunctorTheorems
open CategoryTheory Limits

universe v u u'

example {C : Type u} [Category.{v} C] {D : Type u'} [Category.{v} D]
    [HasLimits D] (G : D ⥤ C) [PreservesLimits G]
    (hG : SolutionSetCondition.{v} G) : G.IsRightAdjoint :=
  isRightAdjoint_of_preservesLimits_of_solutionSetCondition G hG

example {C : Type u} [Category.{v} C] {D : Type u'} [Category.{v} D]
    (G : D ⥤ C) [G.IsRightAdjoint] : SolutionSetCondition.{v} G :=
  solutionSetCondition_of_isRightAdjoint G
```

定理には `LocallySmall.{v} D` も必要です。`D` の射は `Type v` にあるため、Leanはこれをインスタンス `locallySmall_self` として見つけます。
:::
