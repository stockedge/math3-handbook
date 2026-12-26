---
title: プルバックとプッシュアウト
---

$X$ と $Y$ の積はすべてのペアになります。多くの場合、どこかが一致するペア、つまり 2 つのマップ $f \colon X \to Z$ および $g \colon Y \to Z$ の $x$ および $y$ と $f(x) = g(y)$ のペアのみが必要になります。これはプルバックです。そのデュアルは 3 番目のオブジェクトに沿って 2 つのオブジェクトを接着し、G1 のウェッジ和と付加スペースを与えます。

## プルバック

::: definition def:lim-pullback (プルバックとプッシュアウト)
$f \colon X \to Z$ と $g \colon Y \to Z$ を圏の射とします。 $f$ および $g$ の **プルバック スクエア** は、$f \circ p_1 = g \circ p_2$ および以下が成り立つような射 $p_1 \colon P \to X$ および $p_2 \colon P \to Y$ を持つオブジェクト $P$ です。射影 $a \colon T \to X$ および $b \colon T \to Y$ と $f \circ a = g \circ b$ を持つ各 $T$ には、$p_1 \circ u = a$ および $p_2 \circ u = b$ を持つ $u \colon T \to P$ が 1 つだけ存在します。

二重に、$f \colon A \to B$ と $g \colon A \to C$ とします。 $f$ と $g$ の **プッシュアウト スクエア** は、$j_1 \circ f = j_2 \circ g$ のような射 $j_1 \colon B \to S$ と $j_2 \colon C \to S$ を持つオブジェクト $S$ です。また、$b \colon B \to T$、$c \colon C \to T$ と $b \circ f = c \circ g$ の各ペアは、正確に 1 つの $v \colon S \to T$ に対して $b = v \circ j_1$ および $c = v \circ j_2$ として考慮される必要があります。
:::

::: lean def:lim-pullback
:::

オブジェクト $P$ を $X \times_Z Y$ と書き、それを $f$ と $g$ のファイバー積と呼びます。オブジェクト $S$ に対して $B \sqcup_A C$ と書きます。図面では、$P$ の小さなコーナー マークは、その四角形がプルバックであることを示しています。 @fig:lim-pullback は有限集合の平方積とファイバー積を描画します。

::: figure fig:lim-pullback {fig=f6-lim-pullback width=0.9}
左: $f \colon X \to Z$ と $g \colon Y \to Z$ のプルバック スクエア、$X \times_Z Y$ にコーナー マークがあります。 $a \colon T \to X$、$b \colon T \to Y$ と $f a = g b$ のペアは、破線の 1 つのマップだけ因数分解されます。右: $X = \{0, 1, 2, 3\}$、$Y = \{0, 1, 2\}$、$Z = \{0, 1\}$、$f$ と $g$ の剰余を $2$ で割ったもの。ファイバー製品は、$(x, y)$と$f(x) = g(y)$のペア、グリッド$X \times Y$の6つのアクセントポイントのセットです。プログラムはそれを計算し、最大 2 つの要素を持つセット $T$ からのマップのすべてのペアに対してそのプロパティをチェックします。
:::

::: example ex:lim-pullbacks (セットのプルバック)
1. ※ファイバー製品です※ $\mathsf{Set}$の場合、突起が2つあるセットの$X \times_Z Y = \{(x, y) \in X \times Y : f(x) = g(y)\}$はプルバックとなります。その証拠は、@ex:lim-equalizers です。$X \times Y$ 上の $f \circ p_1$ と $g \circ p_2$ のイコライザーです。 $\mathsf{Grp}$ では直積の部分群であり、$\mathsf{Top}$ では積空間の部分空間です。
2. *ファイバー。* $Y = \{z\}$ を $Z$ の点とし、$g$ を含めます。次に、$X \times_Z Y$ は、$(x, z)$ と $f(x) = z$ のペアのセット、つまりファイバー $f^{-1}(z)$ のコピーです。これが名前の理由です。
3. *反転イメージと交差。* $g$ をサブセット $Y \subseteq Z$ の包含とする。この場合、$X \times_Z Y$ は、$p_1$ を含む反転イメージ $f^{-1}(Y)$ のコピーになります。 $f$ が包含物 $X \subseteq Z$ でもある場合、繊維製品は $X \cap Y$ になります。
4. *製品。* $Z$ が終端の場合、$f \circ a = g \circ b$ はすべての $a$ および $b$ に当てはまり、プルバックは製品 $X \times Y$ です。
:::

@fig:lim-pullback のパリティ マップの場合、$(x, y)$ と $x \equiv y \pmod 2$ のペアは、$(0, 0)$、$(0, 2)$、$(2, 0)$、$(2, 2)$、$(1, 1)$、および $(3, 1)$ です。一般的には$|X \times_Z Y| = \sum_{z \in Z} |f^{-1}(z)| \, |g^{-1}(z)|$ですが、ここでは$2 \cdot 2 + 2 \cdot 1 = 6$です。

## 貼り付け補題

プルバックスクエアはうまく組み合わせられます。 @fig:lim-pasting のように、2 つの正方形が並んでいるとします。
$$ \begin{array}{ccccc} A & \xrightarrow{\ a\ } & B & \xrightarrow{\ b\ } & C \\ \downarrow x & & \downarrow y & & \downarrow z \\ D & \xrightarrow{\ d\ } & E & \xrightarrow{\ e\ } & F \end{array} $$
両方の正方形 ($y \circ a = d \circ x$ と $z \circ b = e \circ y$) が交換されると仮定します。次に、外側の長方形も上が $b \circ a$、下が $e \circ d$ となります。

::: proposition prop:lim-pasting (貼り付け補題)
上の図では、右の四角が引き戻しであると仮定します。次に、外側の長方形がプルバックであるとき、左側の正方形はまさにプルバックです。
:::

::: proof
まずは左のマスを引き戻しとします。 $s \colon T \to D$ と $t \colon T \to C$ が $e \circ d \circ s = z \circ t$ を満たすようにします。 $d \circ s$、$t$ のペアは $F$ 上を行き来し、右側の四角形はプルバックです。したがって、$y \circ m = d \circ s$ および $b \circ m = t$ を含む $m \colon T \to B$ は 1 つだけ存在します。 $s$、$m$ のペアは $E$ を介して交換されるため、$x \circ n = s$ および $a \circ n = m$ を持つ $n \colon T \to A$ は 1 つだけ存在します。次に、$x \circ n = s$ と $b \circ a \circ n = t$、つまり $n$ は因数分解です。 $n'$ が別の場合、$a \circ n'$ は $m$ の 2 つの方程式を満たします。したがって、左の正方形によって $a \circ n' = m$、次に $n' = n$ となります。

次に、外側の長方形をプルバックにします。 $s \colon T \to D$ と $m \colon T \to B$ が $d \circ s = y \circ m$ を満たすようにします。続いて$e \circ d \circ s = e \circ y \circ m = z \circ b \circ m$。したがって、$x \circ n = s$ および $b \circ a \circ n = b \circ m$ を含む $n \colon T \to A$ は 1 つだけ存在します。 $a \circ n = m$が必要です。 $a \circ n$ と $m$ は両方とも射 $T \to B$ であり、$y \circ a \circ n = d \circ x \circ n = d \circ s = y \circ m$ 以降、$b$ と同じ合成、および $y$ と同じ合成を持ちます。右側の四角形はプルバックであるため、$(d \circ s, b \circ m)$ から $B$ までのペアの因数分解は一意であり、$a \circ n = m$ になります。 $x \circ n' = s$ および $a \circ n' = m$ を備えた 2 番目の $n'$ も長方形の方程式を満たしているため、$n' = n$ となります。
:::

::: lean prop:lim-pasting
:::

::: figure fig:lim-pasting {fig=f6-lim-pasting width=0.85}
貼り付け補題。左: 2 つの四角形が並んでおり、それぞれがプルバックで、コーナー マークが $A$ と $B$ にあります。右: 外側の長方形。これもプルバックです。プログラムは、最大 4 つの要素を持つセットの $300$ ランダム マップ $d \colon D \to E$、$e \colon E \to F$、および $z \colon C \to F$ を取得します。 $B = E \times_F C$ と $A = D \times_E B$ をペアのセットとして形成し、$(p, (q, r)) \mapsto (p, r)$ が $A$ から $D \times_F C$ への全単射であることを確認します。同じデータで残りの半分をチェックします。長方形と右の正方形がプルバックしている場合、左の正方形は 1 です。
:::

補題はプルバックとなるために正しい平方を必要とします。 $C = E = F$ を 1 点、$B$ を 2 点とし、マップは $b$ と $y$ のみとします。 $A = D$ を 1 つのポイントとし、$x$ を ID とし、$a$ を $B$ にマッピングします。 $D \times_F C$ は 1 点なので、外側の長方形はプルバックです。 $D \times_E B$ には 2 つの点があるため、左側の正方形はそうではありません。

プルバックの最初の使用法: 単型性のプルバックは単型性です。

::: proposition prop:lim-mono-pullback (プルバックは単相性を維持します)
$g \colon Y \to Z$ を単射、$f \colon X \to Z$ を任意の射、$(P, p_1, p_2)$ を $f$ と $g$ のプルバックとする。したがって、$p_1 \colon P \to X$ は単型です。
:::

::: proof
$u, u' \colon T \to P$ が $p_1 \circ u = p_1 \circ u'$ を満たすようにします。それから
$$ g \circ p_2 \circ u = f \circ p_1 \circ u = f \circ p_1 \circ u' = g \circ p_2 \circ u' . $$
$g$ は単型なので、$p_2 \circ u = p_2 \circ u'$。したがって、$u$ と $u'$ は、$(p_1 \circ u, p_2 \circ u)$ から $P$ までのペアの 2 つの因数分解であり、それらは等しいです。
:::

::: lean prop:lim-mono-pullback
:::

$\mathsf{Set}$ では、@ex:lim-pullbacks と同様に、サブセットの反転イメージがサブセットであることを示します。二重ステートメントは、エピモーフィズムのプッシュアウトはエピモーフィズムであると述べています。

## プッシュアウト

プッシュアウトは、$A$ のイメージに沿って $B$ と $C$ を接着します。 @sec:lim-equalizers の構造はそれを計算します。これは、$A$ から共積 $B \sqcup C$ への 2 つの射である $\iota_1 \circ f$ と $\iota_2 \circ g$ の等化器です。

::: example ex:lim-pushouts (セット、スペース、グループのプッシュアウト)
1. *集合* $\mathsf{Set}$において、$B \sqcup_A C$は、$a \in A$に対して$f(a) \sim g(a)$によって生成された同値関係による$B \sqcup C$の商です。 $f$ と $g$ が共通のサブセット $A$ に含まれる場合、それは $B$ と $C$ の結合であり、$A$ は 1 回カウントされます。
2. *ウェッジの合計。* $X$ と $Y$ を点 $x_0$ と $y_0$ を持つ空間とし、$A = \{\ast\}$ を $x_0$ と $y_0$ にマップします。 $\mathsf{Top}$ のプッシュアウトは、$x_0$ を $y_0$ に接着する $X \sqcup Y$ の商です。これは [[wedge-sum|wedge sum]] $X \vee Y$ (G1、@def:spq-wedge) です。 2つの円の場合、@fig:lim-pushoutの8の字になります。
3. *付属スペース* $A \subseteq X$ を閉じ、$f \colon A \to Y$ を連続とします。包含 $A \to X$ と $f$ のプッシュアウトは、$X \sqcup Y$ の $a \sim f(a)$ による商です。これは [[付属スペース|付属スペース]] $X \cup_f Y$ (G1、@def:spq-adjunction) です。ディスクをその境界円に沿った空間に取り付けることは、この種のプッシュアウトです。
4. *群。* $f \colon H \to G$ と $g \colon H \to K$ を準同型射とします。 $\mathsf{Grp}$ のプッシュアウトは、要素 $f(h) g(h)^{-1}$ の通常の閉包による自由積 $G \ast K$ の商です。これは、$G$ と $K$ を $H$ に統合した無料の製品であり、$G \ast_H K$ と書かれます。 $H$ が自明であれば、$G \ast K$ になります。
:::

グループのプッシュアウトは接着の代数です。 G5 のファン カンペンの定理では、パス接続された 2 つの開集合の和集合の基本群は、それらの交点がパス接続され基点を含む場合、この種の押し出しになると述べています。 8 の字の場合、2 つのジェネレーター $\mathbb{Z} \ast \mathbb{Z}$ に空きグループが与えられます。

パッケージ `finlim` の関数 `Pushout` は、$B$ の要素に $0, \dots, |B| - 1$ として番号を付け、その後に $C$ の要素に番号を付けます。各 $a \in A$ の $f(a)$ および $|B| + g(a)$ のクラスに参加します。テスト `TestPushout` は、2 つの点の 2 つのセットを 1 つの点に接着し、2 つの有限セットのくさびである 3 つの点を見つけます。また、$\{0, 1, 2\}$ の点 $0$ と $2$ を 1 点セットに結合し、2 つのクラスを見つけて、@sec:lim-general の一般限界がこのスパンで同じ数値を与えることを確認します。

::: check chk:lim-pullbacks
1. $f, g \colon \mathbb{Z} \to \mathbb{Z}/3$ を両方とも削減 mod $3$ とする。 $\mathbb{Z} \times_{\mathbb{Z}/3} \mathbb{Z}$ を $\mathbb{Z}^2$ のサブセットとして記述します。
2. $X = \{0, \dots, 5\}$、$Y = \{0, \dots, 3\}$、$Z = \{0, 1, 2\}$、および $f$ の $|X \times_Z Y|$ を計算し、$g$ の剰余 mod $3$。
3. $\{1\}$ の $\{1, 2\}$ および $\{1, 3\}$ への 2 つの包含の $\mathsf{Set}$ でのプッシュアウトを見つけます。
:::
