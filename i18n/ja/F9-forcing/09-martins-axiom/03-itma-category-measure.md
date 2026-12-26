---
title: 実数の小さな集合の結合
---

分析には、小さな実数セットについて 2 つの概念があります。 [[meagre-set|meagre]] セットは、[[nowhere-dense-set|nowheredens]] セット (@def:baire-meagre) の可算和集合です。 [[measure-zero|measure zero]] のセットには、任意に短い全長 (@def:leb-measure-zero) の開いた間隔によるカバーがあります。どちらの概念も可算和集合の下で閉じられており、行全体はどちらの意味でも小さくありません (@thm:baire-category、@thm:leb-interval-not-null)。 $\mathrm{MA}(\kappa)$ の下では、それらは $\kappa$ セットの結合の下で閉じられます。

## $\kappa$ ポイントのカバー

まずセクション 9.1 の例を終了します。 $\varepsilon > 0$ と $\mathbb{I}_\varepsilon$ を、全長が $\varepsilon$ 未満である有理端点を持つ開区間のすべての有限和集合の集合とし、$p \supseteq q$ の場合に限り、$p \le q$ とします。最大の条件は$\emptyset$です。

::: example ex:itma-intervals (有限和集合の開集合)
ポセット $\mathbb{I}_\varepsilon$ は可算であるため、ccc が付いています。 $\mathrm{MA}(\kappa)$ を仮定し、$X$ を最大 $\kappa$ 実数のセットとします。 $x \in X$ の場合、セット $D_x = \{p : x \in p\}$ は密です。それぞれの$D_x$を満たすフィルタを$G$とし、$U = \bigcup G$とする。次に、$U$ が開いて、$X \subseteq U$ になります。

$U$ は他に何をカバーしますか?メジャー ゼロの*コンパクト* セット $C$ の場合、セット $D_C = \{p : C \subseteq p\}$ も密です。 $C$ を小さな全長の開いた間隔でカバーし、有限個多くあれば十分です。したがって、$\kappa$ の小節ゼロのコンパクトなセットを同時にカバーできます。ただし、$N$ を、$\mathbb{Q}$ と同様に、$\mathbb{R}$ 内で密なメジャー ゼロのセットとする。密なセットを含む区間の有限和集合は全長が無限であるため、$N$ を含む条件はありません。 $N = \mathbb{Q}$ の場合、ポイントを 1 つずつ処理できるため、これは問題ありません。 $2^{\aleph_0}$ ポイントを持つセット $N$ の場合、これは許可されません。セット $D_x$ が多すぎます。
:::

したがって、メジャー ゼロの一般的なセットには、より大きな条件が必要です。区間の無限結合を考えます。その場合、ポセットは数えられず、ccc は証明を必要とします。

## 測定する

開集合 $p \subseteq \mathbb{R}$ および $\varepsilon > 0$ の場合、$\sum_k |J_k| < \varepsilon$ との開区間 $J_0, J_1, \dots$ でカバーできる場合、$p$ は *$\varepsilon$-small* であると言います。 (空の間隔は許可されます。) 測度理論の言葉で言えば、$p$ のルベーグ測度は $\varepsilon$ よりも小さくなります。必要なのはカバーだけです。

::: lemma lem:itma-open-sets (小さなカバーが付いたオープンセット)
$\varepsilon > 0$ とし、$\mathbb{A}_\varepsilon$ をすべての $\varepsilon$ の小さな開集合の集合とし、$p \supseteq q$ の場合にのみ $p \le q$ とします。

1. $\mathbb{A}_\varepsilon$ には ccc があります。
2. $G$ が $\mathbb{A}_\varepsilon$ のフィルターである場合、$U = \bigcup G$ は最大 $\varepsilon$ の全長の開いた間隔でカバーできます。
:::

::: proof
*パート 1.* $(p_\alpha)_{\alpha < \omega_1}$ を条件のファミリとします。 $\alpha$ ごとに、全長が $\varepsilon$ より短いカバー $(J^\alpha_k)_{k \in \omega}$ または $p_\alpha$ を選択します。間隔を少し長くすることができるので、それらの終点が合理的であると推測できます。各 $n$ について、最初の $n$ 間隔の全長は $\ell_n < \varepsilon$ になります。 $n$ が大きくなるにつれて、$\varepsilon - \ell_n$ は正の数を超えたままになり、他の間隔の合計の長さは $0$ になる傾向があります。したがって、$n = n_\alpha$には
$$ \sum_{k \ge n} |J^\alpha_k| < \tfrac{1}{2} \Bigl( \varepsilon - \sum_{k < n} |J^\alpha_k| \Bigr) . $$
有限リスト $(J^\alpha_k)_{k < n_\alpha}$ は、有理終点を持つ区間で構成されます。このようなリストは数えられるほどしかありません。したがって、同じリストを持つ $\alpha \ne \beta$ があります。全長を$\ell$とします。オープン セット $p_\alpha \cup p_\beta$ がこのリストに含まれ、残りは $\alpha$ に、残りは $\beta$ に含まれます。全長は以下です
$$ \ell + \tfrac{1}{2} (\varepsilon - \ell) + \tfrac{1}{2} (\varepsilon - \ell) = \varepsilon . $$
したがって、$p_\alpha \cup p_\beta$ が条件であり、$p_\alpha$ と $p_\beta$ は互換性があります。

*パート 2.* 開集合 $U$ は、可算多くのペアごとに素な開区間 $I_0, I_1, \dots$ の和集合であり、その構成要素です。 $n$ごとに$\sum_{i < n} |I_i| \le \varepsilon$を表示します。それなら、$I_i$ が私たちが望むカバーです。

$i < n$ の場合、$K_i \subset I_i$ を閉じた有界区間とします。コンパクト セット $K = \bigcup_{i < n} K_i$ は、$G$ のオープン セットでカバーされます。したがって、それらの多くはそれをカバーしています。 $G$ はフィルターであるため、一部の $p \in G$ にはこれらの有限個のセットが含まれます。したがって、$K \subseteq p$、および $K$ には、全長が $\varepsilon$ より短い、間隔 $J_0, J_1, \dots$ によるカバーが付いています。私たちは$\sum_{i < n} |K_i| < \varepsilon$を主張します。 $[a, b]$ を、$K$ を含む最小の閉じた区間とします。これは、$J_k$ と、隣接するセット $K_i$ 間の開いたギャップによってカバーされます。 @thm:leb-interval-not-null とは、これらの長さの合計は少なくとも $b - a$ であり、$b - a$ は $|K_i|$ とギャップの合計です。ギャップは解消され、主張が続きます。 $K_i$ は、必要に応じて $|I_i|$ に近い長さ (または、$I_i$ が無制限の場合は必要な長さ) を持つことができます。ということで$\sum_{i < n} |I_i| \le \varepsilon$。
:::

有限リストの後のカバーの残りの部分は、自由長の半分の長さになる可能性があります。これが、2 つの休符がぴったり合う理由です。 @fig:itma-null は、同じリストを持つ 2 つの条件を示します。

::: figure fig:itma-null {fig=f9-itma-null width=0.95}
全長が $\varepsilon$ 未満の 2 つの条件。これらは、可算リストのセットから得られる長い間隔を共有します。短い休憩は違います。各休符は自由長の半分より短いため、2 つの条件の和集合が再び条件となります。
:::

::: theorem thm:itma-null (MAとメジャーゼロ)
$\mathrm{MA}(\kappa)$ と仮定します。次に、メジャー ゼロの実数の $\kappa$ セットの和集合はメジャー ゼロになります。
:::

::: proof
$N_\xi$ と $\xi < \kappa$ はメジャー ゼロを持つものとし、$\varepsilon > 0$ とします。 $\xi < \kappa$の場合は
$$ D_\xi = \{p \in \mathbb{A}_\varepsilon : N_\xi \subseteq p\} . $$
このセットは濃いですね。 $q \in \mathbb{A}_\varepsilon$に全長$t < \varepsilon$のカバーを持たせます。 $N_\xi$は寸法がゼロなので、全長が$\varepsilon - t$より短い間隔でカバーが付いています。 $r$ をこれらの間隔の和集合とします。すると、$q \cup r$は$q$以下の条件となり、$D_\xi$になります。

@lem:itma-open-sets により、ポーズセット $\mathbb{A}_\varepsilon$ は ccc を持ちます。したがって、$\mathrm{MA}(\kappa)$ は、各 $D_\xi$ を満たすフィルター $G$ を与えます。セット$U = \bigcup G$には各$N_\xi$が含まれており、最大で全長$\varepsilon$の空き間隔でカバーできます。これは各 $\varepsilon > 0$ に当てはまります。したがって、$\bigcup_\xi N_\xi$ はメジャー ゼロを持ちます。
:::

1 点のセットにはメジャー ゼロが付きます。したがって、$\mathrm{MA}(\kappa)$ では、$\kappa$ 実数の各セットはメジャー ゼロを持ち、セクション 9.1 の質問 1 では、MA では答えが Yes になりますが、CH ではありません。この定理は質問 2 に答えます。

## カテゴリ

密度の高いセットはどこにもないため、約束は別の種類になります。私たちは数え切れないほど多くの密な開集合 $U_0, U_1, \dots$ を構築します。条件は、特定の間隔が特定の $U_n$ に属することを示し、一部の $U_n$ が特定の閉集合を満たさないことを約束します。

::: theorem thm:itma-meager (MAとカテゴリー)
$\mathrm{MA}(\kappa)$ と仮定します。その場合、$\kappa$ のわずかな実数セットの和集合はわずかになります。
:::

::: proof
どこにも密でない集合の閉包はどこにも密ではありません。したがって、各貧弱な集合は、どこにも密度のない閉じた集合の可算和集合に含まれます。 $\kappa \cdot \aleph_0 = \kappa$ なので、$N_\xi$ と $\xi < \kappa$ が閉じた密集合がどこにもない場合、$\bigcup_\xi N_\xi$ は貧弱な集合に含まれることを示すだけで十分です。

$B_0, B_1, \dots$ を有理終点を持つ空でない開区間のリストとする。条件は$p = (s, F)$のペアです。ここで、$s$ は自然数のペア $(n, m)$ の有限集合であり、$F$ は $(n, \xi)$ と $n \in \omega$ および $\xi < \kappa$ のペアの有限集合であり、次のようになります。
$$ \text{if } (n, m) \in s \text{ and } (n, \xi) \in F, \text{ then } B_m \cap N_\xi = \emptyset . $$ {#eq:itma-promise}
$(n, m) \in s$ のペアは、「$B_m$ は $U_n$ の一部です」と述べています。ペア $(n, \xi) \in F$ は、「$U_n$ は $N_\xi$ を満たしていません」と言います。 $s \subseteq s'$と$F \subseteq F'$の場合は$(s', F') \le (s, F)$とします。最大の条件は$(\emptyset, \emptyset)$です。

*ccc.* $(s, F)$ と $(s, F')$ が同じ $s$ を持つ条件である場合、$(s, F \cup F')$ は条件であり、両方を拡張します。可算多くの有限集合 $s$ しか存在しません。したがって、数え切れないほど多くの条件のうち、2 つは適合します。

*各 $N_\xi$ は約束を取得します。* $\xi < \kappa$ の場合、$D_\xi$ を、一部の $n$ に対する $(s, F)$ と $(n, \xi) \in F$ の条件のセットとします。これは密です。$(s, F)$ が与えられた場合、$s$ には発生しない $n$ を取得し、$(n, \xi)$ を $F$ に加算します。次に、@eq:itma-promise は何も新しい質問をしません。

*各 $U_n$ は密です。* $n, k \in \omega$ の場合、$E_{n, k}$ を、一部の $m$ に対する $(n, m) \in s$ および $B_m \subseteq B_k$ を含む $(s, F)$ 条件のセットとします。濃いです。 $(s, F)$ が与えられた場合、$\xi_1, \dots, \xi_r$ を $(n, \xi_i) \in F$ の順序数とします。セット $N_{\xi_1}$ は閉じていて密度がどこにもないため、$B_k \setminus N_{\xi_1}$ は開いていて空ではありません。 $N_{\xi_2}$ を続けます。$r$ ステップの後、$B_k \setminus (N_{\xi_1} \cup \dots \cup N_{\xi_r})$ は開いており、空ではありません。つまり、$B_m$ が含まれており、$(s \cup \{(n, m)\}, F)$ が条件となります。

$G$ をこれらの $\kappa + \aleph_0 = \kappa$ 密集合を満たすフィルターとする。 $U_n$ を、一部の $(s, F) \in G$ の $(n, m) \in s$ など、すべての $B_m$ の和集合とします。 $G$ がそれぞれの $E_{n, k}$ と出会うため、オープンで密です。 $\xi < \kappa$にしましょう。次に、一部の $n$ に対して $(n, \xi) \in F$ を備えた $(s, F) \in G$ があります。私たちは$U_n \cap N_\xi = \emptyset$を主張します。 $(n, m) \in s'$を$(s', F') \in G$にしましょう。 $(s, F)$ と $(s', F')$ の共通拡張には両方のペアが含まれるため、$B_m \cap N_\xi = \emptyset$ と @eq:itma-promise になります。

したがって、各 $N_\xi$ は、セット $\mathbb{R} \setminus U_n$ の 1 つに含まれます。これらは数え切れないほど多くのどこにも密度のない閉じた集合であり、それらの結合はわずかです。
:::

この証明では、$\mathbb{R}$ が開集合の可算基底を持つことのみを使用します。したがって、この定理は、たとえば $2^\omega$ や $\omega^\omega$ など、可算基数を持つすべての計量空間で当てはまります。

::: remark rem:itma-baire (より強力な圏定理)
@thm:baire-category までのラインはわずかではありません。したがって、$\mathrm{MA}(\kappa)$ では、行は $\kappa$ の貧弱な集合の和集合ではありません。ただし、それは $2^{\aleph_0}$ ポイントの結合です。再び $\kappa < 2^{\aleph_0}$ が見つかりました。
:::

::: check chk:itma-category-measure
1. 共通部分として有限リストだけでなく完全なカバーを取る場合、$\mathbb{A}_\varepsilon$ が ccc を持っているという証明はどこで失敗しますか?
2. @thm:itma-meager の証明では、すべての $N_\xi$ を欠落した 1 つの密な開集合 $U$ を構築しないのはなぜでしょうか?
3. $\mathrm{MA}(\kappa)$ と仮定します。 $X$ を $\kappa$ 実数のセットとする。次のうちどれが真実ですか: $X$ はわずかです。 $X$ はどこにも密集していません。 $X$ にはメジャー ゼロがあります。 $\mathbb{R} \setminus X$は密ですか？
4. @lem:itma-open-sets のパート 1 の証明で、係数 $\frac{1}{2}$ を含まない最後の合計では何が問題になりますか?
:::
