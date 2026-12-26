---
title: 添加剤のカテゴリー
---

このセクションでは、アーベル群の構造を射の各セットに追加します。この構造を持つカテゴリは前加法的です。前加法カテゴリでは、有限積も共積であり、このオブジェクトは副積です。ゼロオブジェクトと双積を持つ前加法圏は加法的であり、その中での双積間の射は射の行列です。

## 前加法カテゴリ

アーベル群の 2 つの準同型 $f, g \colon A \to B$ の和は $(f + g)(x) = f(x) + g(x)$ であり、これも準同型です。この和により、$\operatorname{Hom}(A, B)$ はアーベル群であり、ゼロ マップはそのゼロになります。構成は合計 $h \circ (f + g) = h \circ f + h \circ g$ および $(f + g) \circ k = f \circ k + g \circ k$ に分布します。

::: definition def:abc-preadditive (前添加剤のカテゴリー)
**前加法圏**は、圏 $\mathcal{C}$ と、各集合 $\operatorname{Hom}(X, Y)$ 上のアーベル群の構造を合わせたもので、合成が双線形になるようにします: すべての射法 $k \colon W \to X$、$f, g \colon X \to Y$、および $h \colon Y \to Z$ について、
$$ h \circ (f + g) = h \circ f + h \circ g , \qquad (f + g) \circ k = f \circ k + g \circ k . $$
:::

::: lean def:abc-preadditive
:::

双線形性により、$h \circ 0 = 0$、$0 \circ k = 0$、および $h \circ (-f) = -(h \circ f)$ が得られます。 3 つの例が続きます。

1. カテゴリ $\mathsf{Ab}$、$\mathsf{Mod}_R$、および $\mathsf{Vect}_K$ は、準同型の点ごとの合計を伴う前加法的です。可換リング $R$ の場合、各 $\operatorname{Hom}(M, N)$ は $R$ モジュール (@prop:modh-hom-module) です。
2. カテゴリ $\mathrm{Mat}_K$ は前加法的です。$n \times m$ 行列は行列の和の下でアーベル群を形成し、行列の積は双線形です。
3. リング $R$ は、1 つのオブジェクト $\ast$ を持つ前加法カテゴリです。射 $\ast \to \ast$ は $R$ の要素、合成 $a \circ b$ は積 $ab$、和は $R$ の和です。 1 つのオブジェクトを持つ前加法圏の公理は、環の公理です。

1 つのオブジェクトを含むリング $\mathbb{Z}$ が示すように、前加法カテゴリにはオブジェクトが 0 である必要はありません。 1 を持つ場合、そのゼロ射は群 $\operatorname{Hom}(X, Y)$ のゼロです。オブジェクト $Z$ は、終端の時点では初期値であり、その後はゼロ オブジェクトになります。実際、$Z$ は、各グループ $\operatorname{Hom}(Z, Y)$ に 1 つの要素がある場合に正確に初期化されます。これは、$f = f \circ 1_Z$ および $f \circ 0 = 0$ 以降、$1_Z = 0$ のときにも当てはまります。同じテスト $1_Z = 0$ は、$Z$ がターミナルの場合にも正確に当てはまります。

## 副産物

$\mathsf{Ab}$ では、直接和 $A \oplus B$ には射影 $p_1(a, b) = a$ および $p_2(a, b) = b$ と、射出 $i_1(a) = (a, 0)$ および $i_2(b) = (0, b)$ があります。突起の場合は製品であり、注入の場合は共製品 (@def:lim-product) です。 5 つの方程式が 4 つのマップを関連付けます。前加法範疇 $\mathcal{C}$ では、オブジェクト $A$ と $B$ の **双積** は、次のような射 $i_1 \colon A \to A \oplus B$、$i_2 \colon B \to A \oplus B$、$p_1 \colon A \oplus B \to A$、および $p_2 \colon A \oplus B \to B$ を持つオブジェクト $A \oplus B$ です。
$$ p_1 i_1 = 1_A , \quad p_2 i_2 = 1_B , \quad p_2 i_1 = 0 , \quad p_1 i_2 = 0 , \quad i_1 p_1 + i_2 p_2 = 1_{A \oplus B} . $$
$n$ オブジェクトの副積 $A_1, \dots, A_n$ は、逆方向に射 $i_j \colon A_j \to A_1 \oplus \dots \oplus A_n$ および $p_j$ を持つオブジェクトで、$k = j$ の場合は $p_k i_j = 1$、$k \ne j$ の場合は $p_k i_j = 0$、および $\sum_j i_j p_j = 1$ になります。 $n = 0$ の場合、最後の方程式は $1 = 0$ となるため、オブジェクトのない副積はゼロ オブジェクトになります。 @fig:abc-biproduct は、2 つのオブジェクトの副積の 4 つのマップを示します。

::: figure fig:abc-biproduct {fig=f6-abc-biproduct width=0.95}
2 つのオブジェクトとその 4 つのマップの二重積、および $\mathsf{Ab}$ の $\mathbb{Z} \oplus \mathbb{Z}$ の同じ 4 つのマップ。左: オブジェクト $A$、$A \oplus B$、$B$、インジェクション $i_1$、$i_2$、プロジェクション $p_1$、$p_2$。方程式 $p_1 \circ i_1 = 1$、$p_2 \circ i_2 = 1$、$p_2 \circ i_1 = 0$、$p_1 \circ i_2 = 0$、および $i_1 \circ p_1 + i_2 \circ p_2 = 1$ により、$A \oplus B$ は積と余積になります。右: 整数行列としての $\mathbb{Z} \oplus \mathbb{Z} = \mathbb{Z}^2$ の 4 つのマップ。プログラムは、5 つの方程式を整数行列の積としてチェックします。また、射影と射影によって、$-3$ から $3$ までのエントリを持つ $\mathbb{Z}$ から $\mathbb{Z}$ までのすべてのマップ上の積と余積が得られることもチェックします。
:::

::: theorem thm:abc-biproduct (副産物は製品と副産物です)
$\mathcal{C}$ を前加法カテゴリとし、$A$ と $B$ をオブジェクトとします。

1. $(A \oplus B, i_1, i_2, p_1, p_2)$ が副積の場合、$(A \oplus B, p_1, p_2)$ は積、$(A \oplus B, i_1, i_2)$ は $A$ と $B$ の共積になります。
2. $(P, p_1, p_2)$ が $A$ と $B$ の積である場合、$i_1 \colon A \to P$ と $i_2 \colon B \to P$ を $p_1 i_1 = 1$、$p_2 i_1 = 0$、$p_1 i_2 = 0$、$p_2 i_2 = 1$ との射とします。したがって、$(P, i_1, i_2, p_1, p_2)$ は副積になります。双対ステートメントは共積にも当てはまります。
:::

::: proof
パート 1 では、$f_1 \colon X \to A$ と $f_2 \colon X \to B$ とし、$u = i_1 f_1 + i_2 f_2$ を置きます。次に、同様に$p_1 u = p_1 i_1 f_1 + p_1 i_2 f_2 = f_1 + 0 = f_1$、$p_2 u = f_2$となります。 $v \colon X \to A \oplus B$ が $p_1 v = f_1$ および $p_2 v = f_2$ も満たす場合、
$$ v = (i_1 p_1 + i_2 p_2) v = i_1 f_1 + i_2 f_2 = u . $$
つまり、$A \oplus B$は製品です。すべての射を逆にして、$i_k$ を $p_k$ と交換しても、前加法圏と副積の公理は変わりません。したがって、$g_1 \colon A \to Y$ および $g_2 \colon B \to Y$ に対する $u = g_1 p_1 + g_2 p_2$ を含む二重引数は、$A \oplus B$ が共積であることを示しています。

パート 2 では、$i_1$ と $i_2$ の選択により、4 つの方程式 $p_k i_j$ が成り立ちます。 $e = i_1 p_1 + i_2 p_2$を入れてください。次に、同様に $p_1 e = p_1 i_1 p_1 + p_1 i_2 p_2 = p_1$、$p_2 e = p_2$ と入力します。アイデンティティ $1_P$ は、$p_1 1_P = p_1$ および $p_2 1_P = p_2$ も満たします。製品の普遍的な特性における独自性により、$e = 1_P$。双対引数は共積のステートメントを証明します。
:::

::: lean thm:abc-biproduct
:::

したがって、前加法範疇では、同じオブジェクトの有限積と有限余積は同じオブジェクトです。 Ａ３に示すように、ＺＸＱ０ＱＸＺでは積ＺＸＱ１ＱＸＺと直和ＺＸＱ２ＱＸＺが一致する。 $\mathsf{Grp}$ では、製品 $G \times H$ と無償製品 $G \ast H$ が異なり、@exr:abc-grp-not-additive は、$\mathsf{Grp}$ が前添加構造を持たないことを示しています。 @exr:abc-prove-biproduct は、パート 1 の余積の半分を双対性なしで書き出します。

## 加法カテゴリと加法関手

::: definition def:abc-additive (加法カテゴリーと加法関数)
**加法カテゴリ**は、ゼロ オブジェクトと 2 つのオブジェクトそれぞれの副積を持つ前加法カテゴリです。前加法圏間の関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、$\mathcal{C}$ のすべての射 $f, g \colon X \to Y$ に対して $F(f + g) = F(f) + F(g)$ の場合、**加法関手**です。
:::

::: lean def:abc-additive
:::

加法カテゴリには、オブジェクトの数に関する帰納法による、オブジェクトの各有限ファミリーの副積があります。加法関手は、合成、和、ゼロ、単位のみを使用するため、二重積の 5 つの方程式を保持します。したがって、各副積を副積に送信します。また、$F(0) = F(0 + 0) = F(0) + F(0)$ 以降、ゼロ射をゼロ射に送信します。追加カテゴリの 3 つの例が続きます。

1. カテゴリ $\mathsf{Ab}$、$\mathsf{Mod}_R$、および $\mathsf{Vect}_K$。直積は双積 (@def:modh-direct-sum) です。
2. カテゴリ $\mathrm{Mat}_K$。 $m$ と $n$ の二乗積は $m + n$ で、$i_1$ は $(m + n) \times m$ 行列 $\left(\begin{smallmatrix} I_m \\ 0 \end{smallmatrix}\right)$ 、$p_1$ は $m \times (m + n)$ 行列 $\left(\begin{smallmatrix} I_m & 0 \end{smallmatrix}\right)$ になります。
3. 有限ランクの [[free-abelian-group|free abelian groups]] の $\mathsf{Ab}$ の完全なサブカテゴリ、および有限アーベル群の完全なサブカテゴリ。それぞれに $0$ が含まれており、直接和で閉じられます。

加法関手の 3 つのインスタンスが続きます。

1. 前加法カテゴリ $\mathcal{C}$ のオブジェクト $X$ の場合、$(f + g) \circ h = f \circ h + g \circ h$ 以降、ホム関手 $\operatorname{Hom}(X, -)$ は加法関手 $\mathcal{C} \to \mathsf{Ab}$ になります。 $\operatorname{Hom}(-, X) \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Ab}$も同様です。
2. アーベル群 $B$ の場合、$(f + g) \otimes 1 = f \otimes 1 + g \otimes 1$ であるため、関手 $- \otimes B \colon \mathsf{Ab} \to \mathsf{Ab}$ は加法的です。関手 $A \mapsto A / 2A$ は加法的であり、$- \otimes \mathbb{Z}/2$ と同型です。
3. 忘却関手 $\mathsf{Mod}_R \to \mathsf{Ab}$ は、準同型射の合計を変更しないため、加法的です。

$\mathsf{Ab}$ の関手 $A \mapsto A \oplus A$ は加法的であり、グループを忘れた関手 $\mathsf{Ab} \to \mathsf{Set}$ は前加法カテゴリ間の関手ではありません。 $f + g$ は対角、行列 $\left(\begin{smallmatrix} f & 0 \\ 0 & g \end{smallmatrix}\right)$ および余対角の合成 $X \to X \oplus X \to Y \oplus Y \to Y$ であるため、双積を維持する加法カテゴリ間の関手は加法的です。

## 射の行列

準同型 $f \colon \mathbb{Z}^2 \to \mathbb{Z}^3$ は $3 \times 2$ 整数行列で与えられ、各エントリは準同型 $\mathbb{Z} \to \mathbb{Z}$ になります。 @fig:abc-matrices は、副積の射影と射影を含むエントリを抽出します。

::: figure fig:abc-matrices {fig=f6-abc-matrices width=0.95}
$\mathsf{Ab}$ の射 $f \colon \mathbb{Z}^2 \to \mathbb{Z}^3$ は、射 $\mathbb{Z} \to \mathbb{Z}$ の $3 \times 2$ 行列であり、合成は行列の積です。左: エントリ $f_{ij} = p_i \circ f \circ i_j \colon \mathbb{Z} \to \mathbb{Z}$ は、インジェクション $i_j$、マップ $f$、およびプロジェクション $p_i$ の複合です。右: $(1, 2)$、$(0, 3)$、$(4, -1)$、および $g \colon \mathbb{Z}^3 \to \mathbb{Z}$ の行 $(1, -1, 2)$ を含む $f$ の場合、複合 $g \circ f$ は行 $(9, -3)$ です。プログラムは、各 $f_{ij}$ を $p_i \circ f \circ i_j$ に対してチェックし、$-3$ から $3$ までのエントリを持つ $\mathbb{Z}^2$ 内のすべての $x$ について $g(f(x)) = 9 x_1 - 3 x_2$ をチェックします。
:::

::: proposition prop:abc-matrices (副積間の射は行列です)
$\mathcal{C}$ を加法カテゴリとし、$A = A_1 \oplus \dots \oplus A_n$ と $B = B_1 \oplus \dots \oplus B_m$ を副積とします。 $f \colon A \to B$ の場合は、$f_{ij} = p_i f i_j \colon A_j \to B_i$ を入力します。それから
$$ f = \sum_{i = 1}^{m} \sum_{j = 1}^{n} i_i f_{ij} p_j , $$
したがって、$f \mapsto (f_{ij})$ は、$\operatorname{Hom}(A, B)$ から、エントリ $f_{ij} \in \operatorname{Hom}(A_j, B_i)$ を持つ $m \times n$ 行列への全単射です。 $f + g$ を $(f_{ij} + g_{ij})$ に送信します。 $g \colon B \to C = C_1 \oplus \dots \oplus C_l$ の場合、コンポジットにはエントリ $(g f)_{kj} = \sum_i g_{ki} f_{ij}$ があります。
:::

::: proof
$f$の両側に$1_B = \sum_i i_i p_i$と$1_A = \sum_j i_j p_j$を挿入します。双線形性により、表示された式である $f = \sum_{i, j} i_i (p_i f i_j) p_j$ が得られます。したがって、エントリによって $f$ が決まります。逆に、$i \ne k$ の場合は $p_k i_i = 0$、$j \ne l$ の場合は $p_j i_l = 0$ となるため、任意の行列 $(h_{ij})$ の射 $h = \sum_{i, j} i_i h_{ij} p_j$ は $p_k h i_l = h_{kl}$ になります。したがって、地図は全単射です。合計は双線形性により入口ごとに計算されます。複合の場合は、
$$ (g f)_{kj} = p_k g f i_j = p_k g \Big( \sum_i i_i p_i \Big) f i_j = \sum_i g_{ki} f_{ij} . $$
:::

::: lean prop:abc-matrices
:::

$\mathsf{Ab}$ と $A_j = B_i = \mathbb{Z}$ では、各 $f_{ij}$ は整数で乗算され、@prop:abc-matrices は $f$ (@prop:modh-free-matrices) の整数行列を与えます。双積マップ自体は行列 $i_1 = \left(\begin{smallmatrix} 1 \\ 0 \end{smallmatrix}\right)$ および $p_1 = \left(\begin{smallmatrix} 1 & 0 \end{smallmatrix}\right)$ です。リング $R$ とモジュール $M$ の場合、$M^n$ の準同型は、リング $\operatorname{End}(M)$ 上の $n \times n$ 行列です。 $M = R$ の場合、マップが左側に作用し、A4 の行列が戻ってくると、このリングは $R^{\mathrm{op}}$ になります。

::: check chk:abc-additive
1. $\mathsf{Ab}$ で、双積 $\mathbb{Z}/2 \oplus \mathbb{Z}/3$ の 4 つのマップを記述し、5 つの方程式を確認します。
2. $f \colon A \oplus B \to A \oplus B$ に $h \colon B \to A$ を含む行列 $\left(\begin{smallmatrix} 1 & h \\ 0 & 1 \end{smallmatrix}\right)$ があるとします。 $f$ の逆数を求めます。
3. リング $\mathbb{Z}$ は、1 つのオブジェクトを持つカテゴリとして、加法的なカテゴリですか?
:::
