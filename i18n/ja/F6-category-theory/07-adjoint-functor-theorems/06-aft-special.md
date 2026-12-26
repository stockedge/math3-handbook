---
title: 特殊随伴関数定理
---

解セットの条件は関手 $G$ に依存し、新しい関手ごとにサイズの新しい境界が必要です。特殊随伴関手定理は、カテゴリ $\mathcal{D}$ のみの 2 つの条件で置き換えられます。 1 つ目は各オブジェクトの部分オブジェクトを制限し、2 つ目は射を区別するオブジェクトのセットを要求します。

## サブオブジェクト

::: definition def:aft-subobject (サブオブジェクト)
$X$ をカテゴリ $\mathcal{C}$ のオブジェクトとする。 2 つの [[monomorphism|monomorphisms]] $m \colon A \to X$ と $m' \colon A' \to X$ は、同型 $u \colon A \to A'$ の $m = m' \circ u$ の場合に等価です。 $X$ の **サブオブジェクト** は、$X$ への単型性の同値クラスです。 $X$ の部分オブジェクトの場合は $\operatorname{Sub}(X)$ と書き、射 $u$ の場合は $m = m' \circ u$ の場合は $[m] \le [m']$ と書きます。
:::

::: lean def:aft-subobject
:::

$m = m' \circ u$ の射 $u$ は、$m'$ が単写性であるため一意であり、$m$ が 1 であるため、単写性です。 $[m] \le [m']$と$[m'] \le [m]$なら、$m = m' \circ u$と$m' = m \circ u'$、つまり$m \circ u' \circ u = m$と$u' \circ u = 1$、そして同様に$u \circ u' = 1$。したがって、$\le$ は $\operatorname{Sub}(X)$ の半オーダーです。 4 つの例が続きます。

1. $\mathsf{Set}$ では、単相性は 1 対 1 マップ (@thm:cat-mono-concrete) です。そのうちの 2 つは、同じ画像を持つ場合にはまったく同等です。したがって、$\operatorname{Sub}(X)$ は、包含順に並べられた $X$ のサブセットのセットです。 @fig:aft-subobjects は $|X| = 3$ の場合を示します。
2. $\mathsf{Grp}$ では、単型は 1 対 1 の準同型であり、$\operatorname{Sub}(G)$ は $G$ の部分群の集合です。
3. $\mathsf{Top}$ では、単相性は 1 対 1 の連続写像です。 $X$ のサブオブジェクトは、部分空間トポロジを含むトポロジを持つサブセット $A$ です。それは部分空間トポロジーである必要はありません。離散空間から非離散空間への恒等写像は単相性です。
4. $\mathsf{CHaus}$ では、一点空間からの写像が示すように、単相 $m \colon A \to K$ は 1 対 1 です。 $A$ の閉じたサブセットのイメージはコンパクトなので、@thm:tcpt-compact-closed によって $K$ で閉じられます。したがって、$m$ は閉じた部分集合に対する準同型写像であり、$\operatorname{Sub}(K)$ は $K$ の閉じた部分集合の集合です。

::: figure fig:aft-subobjects {fig=f6-aft-subobjects width=0.9}
$3$ 要素を含むセットのサブオブジェクトは、その $8$ サブセットです。 $\mathsf{Set}$ の $X = \{1, 2, 3\}$ への単写性は 1 対 1 写像 $m \colon \{1, \dots, k\} \to X$ であり、そのうちの 2 つは、$\{1, \dots, k\}$ の全単射によって異なる場合に同じ部分オブジェクトを与えます。左: $2$ 要素を含むセットからサブセット $\{1, 3\}$ への 2 つの単型性。これらは、$1$ と $2$ の交換によって異なります。右:ハッセ図による $X$ の $8$ サブセット。それぞれ、それをイメージとして持つ単型 $\{1, \dots, k\} \to X$ の数 $k!$ を持ちます。プログラムは、$16$ と $k \le 3$ の $\{1, \dots, k\} \to X$ を 1 対 1 でマッピングし、全単射 $\sigma$ の関係 $m' = m \circ \sigma$ によって並べ替えます。 $8$ クラスがあること、クラスのイメージが $8$ サブセットであること、および $k$ 要素を持つサブセットのクラスに $k!$ メンバーがあることを確認します。
:::

$A$ は任意の同型オブジェクトに置き換えることができるため、同値クラスは適切なクラスになる可能性があります。したがって、$\operatorname{Sub}(X)$ は先験的にクラスのクラスです。上の 4 つの例では、セットと全単射になっています。

::: definition def:aft-well-powered (強力なカテゴリー)
カテゴリ $\mathcal{C}$ は、各オブジェクト $X$ に対して、$X$ の各サブオブジェクトのメンバーを含む $X$ への単型性のセットが存在する場合、**強力**です。
:::

::: lean def:aft-well-powered
:::

上記の 4 つのカテゴリは十分に機能しています。$X$ のサブセット、$G$ のサブグループ、トポロジを持つ $X$ のサブセット、および $K$ の閉じたサブセットがそれぞれセットを形成します。リング、モジュール、ベクトル空間のカテゴリも同様です。カテゴリ $\mathsf{Ord}^{\mathrm{op}}$ はそうではありません。事前順序の各射は単射であり、同型順序数は等しいため、$\mathsf{Ord}^{\mathrm{op}}$ 内の $\alpha$ の部分オブジェクトは順序数 $\beta \ge \alpha$ です。これらは適切なクラスを形成します。

## 共分離集合

::: definition def:aft-coseparating (共分離集合)
カテゴリ $\mathcal{C}$ のオブジェクトの集合 $Q$ は、異なる射の各ペア $f, g \colon X \to Y$ に対して、$h \circ f \ne h \circ g$ を伴う $q \in Q$ および $h \colon Y \to q$ が存在する場合、**共分離集合** です。 $\{q\}$ が共分離セットの場合、オブジェクト $q$ は **共分離器** です。
:::

::: lean def:aft-coseparating
:::

3 つの例が続きます。

1. $\mathsf{Set}$ では、集合 $\{0, 1\}$ がコセパレータです。 $f(x) \ne g(x)$ の場合、$h \colon Y \to \{0, 1\}$ は $f(x)$ を $1$ に送信し、他のすべてのポイントは $0$ に送信します。次に$h(f(x)) = 1$と$h(g(x)) = 0$。
2. フィールド $K$ 上の [[vector-space|vector space]] のカテゴリ $\mathsf{Vect}_K$ では、空間 $K$ が余セパレータです。 $f(v) \ne g(v)$の場合は$w = f(v) - g(v) \ne 0$にします。 $\{w\}$ を $Y$ の基底に拡張し、$h$ を他の基底ベクトル上の $h(w) = 1$ と $h = 0$ を持つ [[線形関数|線形関数]] とします。次に$h(f(v)) - h(g(v)) = 1$。
3. $\mathsf{CHaus}$ では、区間 $[0, 1]$ が余セパレータです。 $Y$ の $f(x) \ne g(x)$ の場合、閉集合 $\{f(x)\}$ と $\{g(x)\}$ は素であり、$Y$ は @thm:sax-compact-normal によって正常になります。ウリソン補題 (@thm:ury-urysohn) は、$h(f(x)) = 0$ および $h(g(x)) = 1$ を伴う連続 $h \colon Y \to [0, 1]$ を与えます。 @fig:aft-coseparator は $h$ を書き込める場合を示します。

::: figure fig:aft-coseparator {fig=f6-aft-coseparator width=0.9}
コンパクトなハウスドルフ空間の 2 つのマップを分離する $[0, 1]$ へのマップ。 $[0, 1]$ から円 $S^1$ までのマップ $f(t) = e^{i \pi t}$ と $g(t) = e^{-i \pi t}$ は異なります。$f$ は円の上半分に沿って走り、$g$ は円の下半分 ($1$ から $-1$) に沿って走ります。左: 円上の 2 つのパス。右: $h(z) = (1 + \operatorname{Im} z)/2$ と $k(z) = (1 + \operatorname{Re} z)/2$ を使用したコンポジット、2 つの連続マップ $S^1 \to [0, 1]$。複合材 $h \circ f$ と $h \circ g$ は異なるため、$h$ は $f$ と $g$ を分離しますが、$k \circ f = k \circ g$ は分離します。プログラムは、$t$ を $201$ ポイントでサンプリングします。 $h \circ f$ と $h \circ g$ が各 $t$ で厳密に $0$ と $1$ の間で異なること、各 $t$ で $k \circ f = k \circ g$ が異なること、およびすべての値が $[0, 1]$ に存在することをチェックします。
:::

すべての完全なカテゴリに共分離セットがあるわけではありません。

::: proposition prop:aft-grp-no-coseparator (Groups have no coseparating set) {lean="none: the proof needs simple groups of every large cardinality, and Mathlib proves that alternating groups are simple only on finite sets"}
カテゴリ $\mathsf{Grp}$ には共分離セットがありません。
:::

::: proof
$Q$ をグループのセットとし、$\kappa$ をすべての $q \in Q$ に対して $\kappa > |q|$ を持つ無限基数とします。 $S$ を $|S| = \kappa$ とのセットとし、$A$ を有限個の点だけを移動する $S$ の偶数順列のグループとする。有限の $F \subseteq S$ ごとに、$A_F \le A$ を、$|F|$ 点上の [[alternating-group|alternating group]] のコピーである $F$ の点のみを移動する偶数置換とします。

グループ $A$ は [[simple-group|simple]] です。 $N \ne 1$ を通常のサブグループとし、$\sigma \in N$、$\sigma \ne 1$、$\sigma \in A_{F_0}$ とする。 $|F| \ge 5$ を持つ有限の $F \supseteq F_0$ ごとに、グループ $N \cap A_F$ は $A_F$ では正常であり、$\sigma$ を含むため、$N \cap A_F = A_F$ by @thm:alt-an-simple になります。 $A$ の各要素は、$A_F$ の中にあるため、$N = A$ になります。

$S$の$b \ne c$の2点を修正します。 $3$ サイクルの $(a \ b \ c)$ と $a \notin \{b, c\}$ は、$A$ の $\kappa$ 異なる要素であるため、$|A| \ge \kappa$ になります。 $f = 1_A$ と $g \colon A \to A$ が各要素を $1$、つまり $f \ne g$ に送信するようにします。 $h \colon A \to q$を$q \in Q$にしましょう。カーネルは正常なので、$1$ または $A$ です。 $|A| > |q|$なので$1$ではありません。したがって、$h$ は各要素を $1$ および $h \circ f = h \circ g$ に送信します。したがって、$Q$ は共分離ではありません。
:::

したがって、以下の特殊定理は $\mathsf{Grp}$ には適用されませんが、一般定理は @prop:aft-free-group によって適用されます。 2 つの定理は異なる根拠をカバーしています。

## 定理

証明にはもう 1 つの補題が必要です。カンマ カテゴリは条件を継承します。 $m$ は、$1$、$1$、$m$、$m$ の正方形がプルバック正方形 (@exr:lim-mono-kernel-pair) である場合に、まさに単型性となるため、極限を保持する関手は単型性を保持します。

::: lemma lem:aft-comma-special (カンマカテゴリは条件を継承します)
$\mathcal{D}$ を完全で強力なものとし、共分離セット $Q$ を使用し、$G \colon \mathcal{D} \to \mathcal{C}$ で制限を維持します。 $X$を$\mathcal{C}$のオブジェクトとする。次に、$(X \downarrow G)$ が完成し、強力な機能を備えています。$(q, f)$ と $q \in Q$ および $f \colon X \to G(q)$ のペアのセット $Q'$ は、$(X \downarrow G)$ の共分離セットになります。
:::

::: proof
コンマ カテゴリは @lem:aft-comma-complete によって完成され、その忘却関手は極限を保持するため、単型性が保持されます。各 $\mathcal{C}(X, G(q))$ はセットであるため、セット $Q'$ はセットです。

$m \colon (A, a) \to (B, b)$ と $m' \colon (A', a') \to (B, b)$ を $(X \downarrow G)$ の単型とする。したがって、$m$ と $m'$ は $\mathcal{D}$ の単型です。それらが $\mathcal{D}$ で等価であり、同型写像 $u$ の $m' = m \circ u$ と仮定します。続いて$G(m) \circ G(u) \circ a' = G(m') \circ a' = b = G(m) \circ a$。 $G$ は単型性を保持するため、$G(u) \circ a' = a$。したがって、$G(u^{-1}) \circ a = a'$ より、$u$ は射 $(A', a') \to (A, a)$、$u^{-1}$ は射 $(A, a) \to (A', a')$ になります。したがって、$u$ は $(X \downarrow G)$ の同型写像であり、$m$ と $m'$ はそこで等価です。次に、$m_i \colon A_i \to B$ を $\mathcal{D}$ 内の $\operatorname{Sub}(B)$ の代表のセットに実行させます。 $G(m_i)$ は単型であるため、各 $i$ には、$G(m_i) \circ a_i = b$ を持つ $a_i$ が最大 1 つあります。 $m = m_i \circ u$ の場合、$a_i = G(u) \circ a$ はそのような射です。したがって、存在するペア $(A_i, a_i)$ は、$(B, b)$ の部分オブジェクトの代表のセットを与え、$(X \downarrow G)$ は十分に検出力があります。

$h \ne k \colon (A, a) \to (B, b)$ にしましょう。次に、$\mathcal{D}$ の $h \ne k$ なので、$t \circ h \ne t \circ k$ を含む $q \in Q$ と $t \colon B \to q$ があります。すると、$t$ は射 $(B, b) \to (q, G(t) \circ b)$、$(q, G(t) \circ b) \in Q'$ になります。
:::

::: lean lem:aft-comma-special
:::

::: lemma lem:aft-special-initial (共分離セットからの初期オブジェクト)
$\mathcal{A}$ を、共分離セット $Q$ を持つ完全で強力なカテゴリとします。次に、$\mathcal{A}$ には初期オブジェクトがあります。
:::

::: proof
$P = \prod_{q \in Q} q$ とし、投影は $\pi_q$ とします。 $P$ の各部分オブジェクトのメンバーを 1 つ含む単型性 $m_i \colon A_i \to P$、$i \in I$ のセットを選択します。 $M$、脚 $n_i \colon M \to A_i$ および $m \colon M \to P$ を、すべての $m_i$ の図の限界とします。つまり、$i$ ごとに $m = m_i \circ n_i$ になります。次に、$m$ は単相性です。$m \circ a = m \circ b$ の場合、$m_i \circ n_i \circ a = m_i \circ n_i \circ b$、つまり、すべての $i$ に対して $n_i \circ a = n_i \circ b$、および極限内の一意性により $a = b$ になります。したがって、$[m]$ は $\operatorname{Sub}(P)$ の最小要素です。

一意性を高めるために、$f, g \colon M \to Y$ と $e \colon E \to M$ をイコライザーにします。すると、$m \circ e$ は単型なので、ある $i$ と同型 $v$ の $m \circ e = m_i \circ v$ になります。それから
$$ m \circ e \circ v^{-1} \circ n_i = m_i \circ n_i = m , $$
$m$ は単型なので、$e \circ v^{-1} \circ n_i = 1_M$ になります。つまり、$f = f \circ e \circ v^{-1} \circ n_i = g \circ e \circ v^{-1} \circ n_i = g$。

存在するには、$Y$ をオブジェクトとします。 $J$ を、$(q, h)$ と $q \in Q$ および $h \colon Y \to q$ のペアのセットとする。 $j \colon Y \to \prod_{(q, h) \in J} q$ にコンポーネント $h$ があり、$k \colon P \to \prod_{(q, h) \in J} q$ にコンポーネント $\pi_q$ があるものとします。 $j \circ a = j \circ b$ の場合、すべての $(q, h) \in J$ に対して $h \circ a = h \circ b$、つまり $Q$ が共分離されるため、$a = b$ になります。したがって、$j$ は単型です。 $(V, v_1, v_2)$ を $k$ と $j$ のプルバックとし、$v_1 \colon V \to P$ と $v_2 \colon V \to Y$ とします。 @prop:lim-mono-pullback により、$v_1$ は単型であるため、$[m] \le [v_1]$、および一部の $w$ については $m = v_1 \circ w$ になります。すると、$v_2 \circ w$ は $M$ から $Y$ への射であるため、$Y$ は $M$ からの射を受け取ります。
:::

::: lean lem:aft-special-initial
:::

::: theorem thm:aft-special (特殊随伴関数定理)
$\mathcal{D}$ を共分離集合を持つ完全な十分にパワーのあるカテゴリとし、$G \colon \mathcal{D} \to \mathcal{C}$ を関手とします。次に、$G$ は、$G$ が制限を保持するときに正確に左随伴を持ちます。
:::

::: proof
右随伴は制限を保持します (@thm:adj-preserves-limits)。逆に、$G$ に制限を保持させます。 $\mathcal{C}$ の各オブジェクト $X$ について、カテゴリ $(X \downarrow G)$ は、@lem:aft-comma-special によって @lem:aft-special-initial の条件を満たします。したがって、初期オブジェクトがあり、$G$ には @lem:aft-comma-initial による左随伴があります。
:::

::: lean thm:aft-special
:::

この定理は **特殊随伴関手の定理** です。その証明により、$(P, p)$ の最小サブオブジェクトとして $F(X)$ が構築されます。ここで、$P = \prod_{(q, f) \in Q'} q$ と $p \colon X \to G(P)$ は、コンポーネント $f$ を持ちます。 3 つの例で、これが何をもたらすかを示します。

1. $I \colon \mathsf{CHaus} \to \mathsf{Top}$ を含めます。カテゴリ $\mathsf{CHaus}$ は完全 (@prop:aft-compact-complete) で、十分な出力があり、コセパレータ $[0, 1]$ を備えています。ここで、$Q'$ は連続マップ $X \to [0, 1]$ の集合 $J$ であるため、$P = [0, 1]^J$ と $p = e$ は @prop:adj-stone-cech のマップになります。 $(P, e)$ のサブオブジェクトは、$e(X)$ を含む $P$ の閉じたサブセットです。最も少ないのは、第 6 章の $\beta X$ である $e(X)$ のクローズです。
2. $U \colon \mathsf{Vect}_K \to \mathsf{Set}$ を忘却関手とします。カテゴリ $\mathsf{Vect}_K$ は完全で、$U$ は制限を保持し、サブオブジェクトは部分空間で、$K$ は余セパレータです。セット $S$ の場合、$Q'$ はマップ $S \to K$ のセット $K^S$、つまり $P = K^{K^S}$ と $p(s) = (u(s))_{u \in K^S}$ です。 $(P, p)$ の最小サブオブジェクトは、$p(S)$ のスパン、つまり $S$ 上の自由ベクトル空間です。
3. $\mathsf{Set}$ では、完全で十分な能力があり、共分離器 $\{0, 1\}$ があり、制限を保持する各関手 $\mathsf{Set} \to \mathcal{C}$ には左共結合があります。たとえば、$Z \mapsto Z^Y$ は制限を保持し、その左随伴は $- \times Y$ (@prop:adj-exponential) です。

::: check chk:aft-special
1. 次数 $6$ の循環グループが $\mathsf{Grp}$ に持つサブオブジェクトはいくつありますか?
2. $\mathbb{Z}$ は $\mathsf{Ab}$ のコセパレータですか? $\mathbb{Z}/2$ のアイデンティティとゼロ マップでテストします。
3. @lem:aft-special-initialの証明で、$m_i$全体の図が小さいのはなぜですか?
:::
