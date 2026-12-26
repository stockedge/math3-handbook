---
title: この形式のコーエンの定理
---

空間 $2^{\omega_2 \times \omega}$ の点 $x$ を取ります。これは、$\omega_2$ 行と $\omega$ 列があり、0 と 1 で埋められたテーブルです。 $U_{\alpha, n}$ を、行 $\alpha$、列 $n$ に $1$ を持つすべてのテーブルのセットとする。次に、一連のテーブルを真理値として読み取ります。 「実$\alpha$の中にある$n$の番号」の値が、設定された$U_{\alpha, n}$となります。実数 $\alpha$ と $\beta$ が等しくなるのはいつですか?値は、2 つの行がどこでも一致するテーブルの開いたセットです。空ではないオープン セットには、有限のエントリ リストを持つすべてのテーブルが含まれるため、これを行うことはできません。値は$0$です。実数の名前は $\omega_2$ あり、そのうちの 2 つは値 $1$ とは異なります。

これがコーエンの証明の前半です。後半では、セクション 6.3 と同様に、枢機卿は枢機卿であり続けなければなりません。

## 代数とそのアンチチェーン

製品トポロジ (@def:tych-cantor-cube) を $X = 2^{\omega_2 \times \omega}$ とし、$\mathbb{B} = \operatorname{RO}(X)$ とします。条件 $p \in \operatorname{Fn}(\omega_2 \times \omega, 2)$ の場合は $[p] = \{x \in X : p \subseteq x\}$ とします。これらのセットは開いていても閉じていて、空ではなく、トポロジの基礎を形成します。私たちは$\mathbf{V}$で活動しており、$\omega_1$と$\omega_2$は$\mathbf{V}$の枢機卿です。

完全なブール代数は、$0$ を満たす非ゼロ要素の各セットが可算である場合、ccc を持ちます。ポセット$\mathbb{B}^+$(@def:cnch-ccc)のcccです。

::: lemma lem:fpax-ccc (代数には ccc があります)
代数 $\mathbb{B} = \operatorname{RO}(2^{\omega_2 \times \omega})$ には ccc があります。
:::

::: proof
$A \subseteq \mathbb{B}$ を空でない通常の開集合の集合とし、空の交差を持つペアごとにします。 $U \in A$ ごとに、条件 $p_U$ と $[p_U] \subseteq U$ を選択します。 $U \ne V$の場合は$[p_U] \cap [p_V] = \emptyset$があります。したがって、両方の条件と $p_U \perp p_V$ を拡張する関数はありません。したがって、$U \mapsto p_U$ は 1 対 1 であり、そのイメージは $\operatorname{Fn}(\omega_2 \times \omega, 2)$ のアンチチェーンです。これは、Δ系補題の結果である @prop:cnch-ccc によって数えられます。
:::

## カージナルスは値 1 を維持します

次の補題は @lem:cnch-approximation で、値は $\mathbb{B}$ です。フィルターがないため、証明は短くなります。

::: lemma lem:fpax-ccc-values (可能な値が少ない)
$\mathbb{B}$ を ccc を使用した完全なブール代数とする。 $A$ と $B$ をセットとし、$f$ を $\mathbb{B}$ 名とし、$c \le \lVert f \text{ is a function from } \check{A} \text{ to } \check{B} \rVert$ とします。次に、各 $a \in A$ に対して、セット $F(a) = \{b \in B : c \wedge \lVert f(\check{a}) = \check{b} \rVert \ne 0\}$ は可算です。
:::

::: proof
$b \in F(a)$ の場合は $u_b = c \wedge \lVert f(\check{a}) = \check{b} \rVert$ とします。 $b \ne b'$にしましょう。関数は 1 つの場所に 1 つの値しか持たないため、@thm:fpax-boolean-soundness および @lem:fpax-check による $u_b \wedge u_{b'} \le \lVert \check{b} = \check{b}' \rVert = 0$ になります。したがって、$u_b$ は非ゼロであり、ペアごとに素です。 cccといっても数えられるほどしかありません。
:::

::: proposition prop:fpax-cardinals (値 1 の基数)
$\mathbb{B}$ を ccc をもつ完全なブール代数とし、$\kappa$ を無限基数とします。次に$\lVert \check{\kappa} \text{ is a cardinal} \rVert = 1$。 「$\check{\omega}_1$ は最初の不可算基数です」および「$\check{\omega}_2$ は 2 番目の不可算基数です」という文の値は $1$ です。
:::

::: proof
*最初の主張* 「$x$ は順序数」、「$x = \omega$」は $\Delta_0$ です。したがって、@lem:fpax-check により、要求は $\kappa = \omega$ に当てはまり、$\kappa > \omega$ の場合、名前 $\check{\kappa}$ は値 $1$ を持つ順序数です。それが $1$ 未満の値を持つ基数であるとします。次に、「関数は一部の $\delta \in \check{\kappa}$ を $\check{\kappa}$ にマップします」は、$0$ 以外の値を持ちます。この値は、$\check{\delta}$ と $\delta < \kappa$、およびすべての名前 $g$ に対する結合です。したがって、$\delta < \kappa$ と $g$ という名前があり、$c = \lVert g \text{ is a function from } \check{\delta} \text{ onto } \check{\kappa} \rVert$ は $0$ ではありません。 $a \in \delta$ の @lem:fpax-ccc-values の可算集合 $F(a) \subseteq \kappa$ を考えます。それらの結合には最大でも $|\delta| \cdot \aleph_0 < \kappa$ 要素 (@thm:crd-union-bound) が含まれます。したがって、それらのどれにも $\gamma < \kappa$ はありません。 $g$がついているので、$c \le \lVert \exists x \in \check{\delta}\ g(x) = \check{\gamma} \rVert = \bigvee_{a \in \delta} \lVert g(\check{a}) = \check{\gamma} \rVert$。ただし、$\gamma \notin F(a)$ 以降は、$a$ ごとに $c \wedge \lVert g(\check{a}) = \check{\gamma} \rVert = 0$ になります。結合の法則により、$c = 0$。これは矛盾です。

*2 番目のクレーム* $0 < \alpha < \omega_1$ とします。 $\mathbf{V}$ には、$\omega$ から $\alpha$ への関数 $h$ があります。 「$h$ は $\omega$ から $\alpha$ への関数です」は $\Delta_0$ であるため、$\check{h}$ は、値 $1$ を持つ $\check{\omega}$ から $\check{\alpha}$ への関数です。したがって、値 $1$ では、$\check{\omega}_1$ より下の各順序数は可算であり、$\check{\omega}_1$ は不可算基数です。同様に、$0 < \alpha < \omega_2$ を持つ各順序数 $\alpha$ は $\omega_1$ のイメージであるため、$\check{\omega}_1$ と $\check{\omega}_2$ の間には基数がありません。
:::

セクション 6.3 では、関数 $F$ が $M$ で見つかり、そこで共用体がカウントされました。ここではすべてが $\mathbf{V}$ にあり、「$M[G]$ にある」は「値が $c$ である」になっています。

## CH の値は 0 です

::: theorem thm:fpax-cohen (ブール値を使用したコーエンの定理)
$\mathbb{B} = \operatorname{RO}(2^{\omega_2 \times \omega})$ にしましょう。 $\mathbf{V}^{\mathbb{B}}$ では、文 $2^{\aleph_0} \ge \aleph_2$ の値は $1$ であり、CH の値は $0$ です。
:::

::: proof
*実数の名前。* セット $U_{\alpha, n}$ は開いたものと閉じたものであるため、$\mathbb{B}$ になります。 $\alpha < \omega_2$の場合は$c_\alpha = \{(\check{n}, U_{\alpha, n}) : n < \omega\}$とします。 @lem:fpax-check、$\lVert \check{n} \in c_\alpha \rVert = \bigvee_m U_{\alpha, m} \wedge \lVert \check{n} = \check{m} \rVert = U_{\alpha, n}$ による。 $\lVert c_\alpha \subseteq \check{\omega} \rVert = 1$も。

*異なる行* $\alpha \ne \beta$ と $u = \lVert c_\alpha = c_\beta \rVert$ とします。各 $n$ について、@prop:fpax-bvm-equality のパート 5 は $u \wedge U_{\alpha, n} \le U_{\beta, n}$ と $u \wedge U_{\beta, n} \le U_{\alpha, n}$ を与えます。したがって、各テーブル $x \in u$ は、すべての $n$ について $x(\alpha, n) = x(\beta, n)$ を満たします。 $u \ne \emptyset$ だとします。次に、ある条件の $[p] \subseteq u$ $p$。 $p$ は有限であるため、$(\alpha, n)$ と $(\beta, n)$ が $\operatorname{dom}(p)$ に含まれないような $n$ が存在します。したがって、一部の $x \in [p]$ には $x(\alpha, n) = 0$ と $x(\beta, n) = 1$ があり、矛盾しています。したがって、$u = 0$。

*1 つの機能* $C = \{(\operatorname{op}(\check{\alpha}, c_\alpha), 1) : \alpha < \omega_2\}$ にしましょう。選択公理の証明と同様に、$C$ は、値 $1$ を持つ $\check{\omega}_2$ 上の関数です。その値は $\check{\omega}$ のサブセットです。 $\alpha \ne \beta$ の場合は $\lVert c_\alpha = c_\beta \rVert = 0$ であるため、値 $1$ と 1 対 1 になります。

*終わり。* @prop:fpax-cardinals により、$\check{\omega}_2$ は、値 $1$ を持つ 2 番目の不可算基数です。したがって、「2 番目の不可算基数から $\mathcal{P}(\omega)$ への 1 対 1 関数が存在します」の値は $1$ になります。この文は $2^{\aleph_0} \ge \aleph_2$ であり、ZFC の公理を使用すると、$\neg$CH を意味します。 @thm:fpax-bvm-zfc および @thm:fpax-boolean-soundness、$\lVert \neg \mathrm{CH} \rVert = 1$ による。ということで$\lVert \mathrm{CH} \rVert = 0$。
:::

::: corollary cor:fpax-cohen (CHは証明できない)
ZFC が一貫している場合、ZFC は CH を証明しません。
:::

::: proof
@thm:fpax-cohen の証明は ZFC の証明であり、$0 \ne 1$ は $\mathbb{B}$ の証明です。 @cor:fpax-independenceを使用してください。
:::

これは@thm:cnch-independenceの半分です。 $M$、$G$、および $M$ での強制法の定義可能性の 3 つが失われています。 3 つのことは残っています: Δ システムの補題、可能な値のカウント、および有限個の場所のみを参照する条件です。これらはコーエンの定理の数学的表現であり、@fig:fpax-cohen-map はそれらがどのように適合するかを示しています。

::: figure fig:fpax-cohen-map {fig=f9-fpax-cohen-map width=0.95}
証明の補題とそれが成立するセクション。左の列は、Δ系補題からの基数の連鎖です。 「公理」と「健全性」のボックスはロジックであり、他のすべての文でも同様です。
:::

## Lean 3 のプロジェクトのマップ

Han と van Doorn [@han2020] は、この証明を Lean 3 で形式化しました。私たちは、2026 年 12 月 25 日に彼らのプロジェクト Flypitch [@flypitch2024] のパブリック リポジトリを読みました。そのフォルダー `src` には、22,499 行を含む 31 個のファイルがあります。この表では、この章の手順に属するファイルの名前を示します。

|ファイル |行 |コンテンツ |この巻のどこに |
|---|---|---|---|
| `fol`、`zfc`、`zfc_expanded` | 3779 |公式、導出、公理 |セクション 12.3 |
| `pSet_ordinal` | 1391 |ツリーとしての順序数 |セクション 12.2 |
| `bfol` | 1238 |価値観のある健全性 | @thm:fpax-boolean-soundness |
| `bvm`、`bvm_extras`、`bvm_extras2` | 6015 |名前、その値、公理 |セクション 12.4 および 12.5 |
| `regular_open_algebra`、`cantor_space` | 1168 |代数とその CCC | |
| `set_theory` | 713 | Δ系の補題 | @lem:cnch-delta-system |
| `forcing` | 567 | $\omega_2$ 異なる実数、$\neg$CH | |
| `collapse`、`forcing_CH` | 1561年 | 2 番目の代数、CH |セクション 6.6 |
| `summary` | 96 |最後のステートメント | @def:fpax-independence-statement |

定理を含むファイルは、小さいファイルの 1 つです。作業のほとんどは名前のモデルにあり、「$x$ は関数です」などのステートメントの値について 6,000 行以上あります。

残りの半分の「ZFC は $\neg$CH を証明しない」については、プロジェクトは $\mathbf{L}$ を使用しません。これは、$\omega_1$ から $\mathcal{P}(\omega)$ までの可算部分関数に対して 2 番目の代数を使用し、CH の値が $1$ であることを示します。セクション 6.6 では、モデル $M[G]$ についても同じことを行います。

::: check chk:fpax-cohen
1. @thm:fpax-cohen の証明では、5 列の空間 $2^{\omega_2 \times 5}$ の引数はどこで止まるでしょうか?
2. 「$\check{0} \in c_\alpha$ または $\check{0} \in c_\beta$」の値は何ですか? $x(\alpha, 0) = 0$ というテーブルはありますか?
3. $\mathbf{V}$ の $2^{\aleph_0} = \aleph_5$ とします。 $\mathbf{V}^{\mathbb{B}}$ の $2^{\aleph_0}$ について何がわかっていますか?
4. このセクションの補題のうち、ポーズセット $\operatorname{Fn}(\omega, \omega_1)$ に対して失敗するものはどれですか。また、その補題が完了するための「$\check{\omega}_1$ は可算である」の値は何ですか?
:::
