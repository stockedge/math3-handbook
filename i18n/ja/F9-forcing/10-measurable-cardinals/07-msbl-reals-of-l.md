---
title: Lがどのくらい小さくなるか
---

スコットの定理によれば、測定可能な基数がある場合、$\mathbf{L}$ がすべてではありません。最初の欠落セットがどこにあるのかは示されていません。大きな順位になる可能性があります。このセクションでは、それが一番下にあります。ほとんどすべての実数が欠落しています。前と同様、*real* は $\omega$ のサブセット、または $2^\omega$ のその特性関数です。

## 小さな部品を含む大きなサブモデル

この方法はモデル理論に基づいています。サイズ $\kappa$ の構造体と小さな部品 $P$ を考えます。下向きのレーベンハイム・スコレム定理により、小さな基本部分構造を見つけることができます。ここでは、$\kappa$ 要素を含む *大きく*、$P$ の要素がわずかしか含まれていないものが必要です。可測基数については、セクション 10.3 の分配定理によって得られます。

::: lemma lem:msbl-rowbottom-model (可算部分を含む大規模なサブモデル)
$\kappa$ を測定可能な基数とする。 $\mathfrak{A}$ を、サイズ $\kappa$ のユニバース $A$ を持つ可算言語の構造体とし、$P \subseteq A$ を $|P| < \kappa$ とする。次に、$B \cap P$ が可算であるようなサイズ $\kappa$ のユニバース $B$ を持つ基本部分構造 $\mathfrak{B} \preccurlyeq \mathfrak{A}$ があります。
:::

::: proof
これはこのセクションの最も難しい証明です。最初に読むときはスキップできます。

*Skolem 関数。* 言語の式 $\varphi(y, x_1, \dots, x_n)$ ごとに、$h_\varphi(\bar{a})$ が $\mathfrak{A} \models \varphi[b, \bar{a}]$ がある場合は $b$ になるような関数 $h_\varphi : A^n \to A$ を選択します。変数のない式 $x_i$ は、発生しない式を取得するため、$n \ge 1$ になります。 $T$ を、射影 $t(a_1, \dots, a_n) = a_i$ とすべての $h_\varphi$ を含み、合成の下で閉じられる $n \ge 1$ を持つ最小の関数セット $t : A^n \to A$ とします。セットの$T$はカウント可能です。 $X \subseteq A$ が空でない場合、タルスキー・ヴォート検定 (@thm:lsk-tarski-vaught) によると、$X$ からのすべての値 $t(\bar{a})$ と $t \in T$ および $\bar{a}$ のセットは、基本部分構造の世界になります。

*色。* $\kappa$ 上の全単射 $e : \kappa \to A$ と通常のウルトラフィルター $U$ を修正します。 $n$ 変数を持つ各 $t \in T$ について、$[\kappa]^n$ のセットに色を付けます。 $\xi_1 < \dots < \xi_n$の場合は
$$ F_t(\{\xi_1, \dots, \xi_n\}) = \begin{cases} t(e(\xi_1), \dots, e(\xi_n)) & \text{if this element is in } P, \\ * & \text{if not,} \end{cases} $$ {#eq:msbl-term-color}
ここで、$*$ はもう 1 色です。最大で $|P| + 1 < \kappa$ 色があります。 @thm:msbl-rowbottom により、$F_t$ と同種のセット $H_t \in U$ が存在します。 $H = \bigcap_{t \in T} H_t$にしましょう。 $T$ は可算なので、$H \in U$、したがって $|H| = \kappa$ となります。

*サブモデル。* $B$ を、$t(e(\xi_1), \dots, e(\xi_n))$ と $t \in T$ および $\xi_1, \dots, \xi_n \in H$ のすべての値のセットとします。この場合、$B$ は基本部分構造 $\mathfrak{B}$ のユニバース、および各 $\xi \in H$ の $e(\xi) \in B$ になります。つまり$|B| = \kappa$。

*可算部分* $b \in B \cap P$ とするので、$b = t(e(\xi_1), \dots, e(\xi_n))$ となります。順序数 $\xi_1, \dots, \xi_n$ は任意の順序で指定でき、一部の順序は等しい場合があります。異なるものを昇順に $\eta_1 < \dots < \eta_m$ として書き込みます。次に、$b = t'(e(\eta_1), \dots, e(\eta_m))$ です。ここで、$t'$ は、いくつかの投影が挿入された $t$ です。この $t'$ は、$T$ にあります。つまり、$b = F_{t'}(\{\eta_1, \dots, \eta_m\})$、そしてこれは、$F_{t'}$が$[H]^m$にある1つの色です。したがって、$b$ は $t'$ によって決定され、$B \cap P$ には最大でも $|T| = \aleph_0$ 要素が含まれます。
:::

## L の実数

ここで、補題を構造 $(L_\kappa, \in)$ と部品 $P = \mathcal{P}(\omega) \cap \mathbf{L}$ に適用します。残りは凝縮補題によって行われます。実体を移動せずにサブモデルをまとめます。

::: theorem thm:msbl-reals-of-l (可算多くの実数のみが構築可能です)
可測基数がある場合、$\mathbf{L}$ の実数のセットは可算です。
:::

::: proof
$\kappa$ を測定可能とし、$P = \mathcal{P}(\omega) \cap \mathbf{L}$ とします。 $\mathbf{L}$ に適用される @lem:gchl-subsets により、$P$ の各要素は $\delta = \omega_1^{\mathbf{L}} \le \omega_1 < \kappa$ の $L_\delta$ になります。つまり$P \subseteq L_\kappa$。 $\kappa$ は強力な制限であるため、$|L_\kappa| = \kappa$ と $|P| \le 2^{\aleph_0} < \kappa$ があります。 @lem:msbl-rowbottom-model には、$|X| = \kappa$ と $X \cap P$ が数えられるように、$(X, \in) \preccurlyeq (L_\kappa, \in)$ を持つ $X$ があります。

@prop:cstr-l-kappa のパート 2 により、凝縮補題の文 $\sigma$ は $L_\kappa$ で真になります。したがって、@thm:gchl-condensation によって、$X$ の崩壊 $\pi$ は、$X$ から $L_\beta$ ($\beta \le \kappa$) への同型写像になります。 $|L_\beta| = |X| = \kappa$ なので、$\beta = \kappa$ になります。したがって、$\pi$ は、$(X, \in)$ からすべての $(L_\kappa, \in)$ への同型写像です。

数値 $0, 1, 2, \dots$ とセット $\omega$ は $L_\kappa$ で定義できます。したがって、それらは $X$ にあり、$\omega \cup \{\omega\}$ は $X$ の推移的なサブセットです。凝縮補題のパート 2 により、$\pi$ はその各要素を修正します。

では、$x \in P$ にしてみましょう。次に、$x \in L_\kappa$、つまり $y \in X$ の場合は $x = \pi(y)$ になります。 $x \subseteq \omega = \pi(\omega)$ と $\pi$ は同型であるため、「$y \subseteq \omega$」は $X$ で真になり、$L_\kappa$ でも同様になります。つまり、$y \subseteq \omega \subseteq X$、および$x = \pi(y) = \{\pi(n) : n \in y\} = y$です。したがって、$x \in X \cap P$。これは $P \subseteq X \cap P$ を示しており、$P$ は可算です。
:::

@fig:msbl-small-l は状況を示します。 $\mathbf{L}$ の内部では、集合 $P$ が実数行全体であり、そこでは数えられません。 $\mathbf{V}$ では、可算点のセットです。特にルベーグ尺度$0$があり、$\mathbf{L}$にない実体があります。

::: figure fig:msbl-small-l {fig=f9-msbl-small-l width=0.85}
$\mathbf{V}$ の実数直線内の可算点のセットとしての $\mathbf{L}$ の実数のセット。右側は高さです。$\omega_1^{\mathbf{L}}$ は可算順序数で、真の $\omega_1$ は $\mathbf{L}$ のアクセス不可能な基数です。
:::

同じ証明でさらに多くのことがわかり、$\omega_1^{\mathbf{L}}, \omega_2^{\mathbf{L}}, \dots$ という名前は可算順序数の名前であることがわかります。

::: corollary cor:msbl-omega-one ($\omega_1$ は L ではアクセスできません)
測定可能な基数があるとしましょう。この場合、$\mathcal{P}(\alpha) \cap \mathbf{L}$ は可算順序数 $\alpha$ ごとに可算可能であり、「$\omega_1^{\mathbf{V}}$ はアクセスできない基数である」は $\mathbf{L}$ で真になります。
:::

::: proof
有限 $\alpha$ の場合、集合 $\mathcal{P}(\alpha)$ は有限です。 $\omega \le \alpha < \omega_1$にしましょう。最後の証明を $P = \mathcal{P}(\alpha) \cap \mathbf{L}$ で繰り返し、各 $\xi \le \alpha$ の定数を言語に追加します。言語はまだ数えることができます。順序数 $\omega_1$ は、$\mathbf{L}$ および $\alpha \subseteq \omega_1$ の基数です。したがって、$\mathbf{L}$ の @lem:gchl-subsets により、$P \subseteq L_{\omega_2} \subseteq L_\kappa$ が得られます。 $|P| \le 2^{\aleph_0} < \kappa$があります。補題の集合 $X$ には、定数があるため、$\alpha + 1$ が含まれます。したがって、$\pi$ は $\alpha \cup \{\alpha\}$ の各要素を修正し、前と同様に、各 $x \in P$ は $X$ 内にあります。したがって、$P$ は可算です。

$\theta = \omega_1^{\mathbf{V}}$ にしましょう。これは、$\mathbf{V}$ では通常の不可算基数であり、$\mathbf{L}$ でも同様です。 $\mu < \theta$ を $\mathbf{L}$ の枢機卿とします。 $\mathbf{L}$ には、$\mathcal{P}(\mu) \cap \mathbf{L}$ から順序数 $(2^\mu)^{\mathbf{L}}$ への全単射があります。最初の部分では、この順序数は $\mathbf{V}$ で数えられるため、$(2^\mu)^{\mathbf{L}} < \theta$ になります。したがって、$\theta$ は $\mathbf{L}$ の強力な制限です。
:::

これを第 6 章と比較してください。強制法的に $\mathbf{L}$ に実数を追加できますが、Cohen のポセットを使用すると、$\omega_1^{\mathbf{L}}$ は基数のままになります。連続体のはるか上にある可測基数により、$\omega_1^{\mathbf{L}}$ は可算可能になります。実数をはるかに上回る集合に関するステートメントは、実数についての何かを決定します。

## ゼロシャープ

これらの結果にはより明確な形式があり、必要なのは自然数のセットのみです。私たちは証拠なしにそれを述べます。完全な理論は F16 にあります。 $\lambda$ を極限順序数とします。各式 $\varphi(x_1, \dots, x_n)$ と、$I$ のすべての $\xi_1 < \dots < \xi_n$ および $\eta_1 < \dots < \eta_n$ の場合、セット $I \subseteq \lambda$ は、$L_\lambda$ の *識別できない* セットです。
$$ (L_\lambda, \in) \models \varphi[\xi_1, \dots, \xi_n] \iff (L_\lambda, \in) \models \varphi[\eta_1, \dots, \eta_n] . $$ {#eq:msbl-識別不能}

::: definition def:msbl-zero-sharp (ゼロシャープ)
$L_\lambda$ が不可算の識別不可能なセットを持つような極限順序数 $\lambda$ がある場合、$0^\#$ が *存在する* と言います。この場合、**ゼロシャープ**は、$x_1 = \omega_1, \dots, x_n = \omega_n$ の $(L_{\omega_\omega}, \in)$ に当てはまる、すべての $n$ に対するすべての式 $\varphi(x_1, \dots, x_n)$ の数のセット $0^\#$ です。
:::

ここで、各式には固定コーディングによる数値が付けられているため、$0^\#$ は実数になります。測定可能な基数 $\kappa$ は、そのような識別不能なものを一度に与えます。各有限セット $\{\xi_1 < \dots < \xi_n\} \subseteq \kappa$ を、$\xi_1, \dots, \xi_n$ の $L_\kappa$ に当てはまる式のセットで色付けします。最大で$2^{\aleph_0} < \kappa$色があります。 @thm:msbl-rowbottom のパート 2 には、サイズ $\kappa$ の同種の $H$ があり、$H$ は識別できないもののセットです。

::: theorem thm:msbl-silver (シルバー)
$0^\#$ が存在するとします。次に、これらのプロパティを持つ順序数の閉じた無制限のクラス $I$ があります。これには、$\mathbf{V}$ の各不可算基数が含まれており、各不可算基数 $\kappa$ のセット $I \cap \kappa$ は、$L_\kappa$ の識別できない基数のセットです。すべての不可算基数 $\kappa < \lambda$ に対して $(L_\kappa, \in) \preccurlyeq (L_\lambda, \in)$ があり、$\kappa$ と $\lambda$ は $\mathbf{L}$ ではアクセスできません。
:::

ジャック・シルバーは、彼の論文 [@silver1971] でこれを証明しました。 [@jech2003, Chapter 18] と [@kanamori2003, Section 9] という本にはその証拠とその逆の方向性が記載されています。したがって、$0^\#$ が存在する場合、$\mathbf{L}$ は $\aleph_1, \aleph_2, \dots$ と $\mathbf{V}$ の枢機卿を区別できません。本物の$0^\#$は$\mathbf{L}$にはありません。それが存在しない場合、ロナルド ジェンセンの定理によれば、$\mathbf{L}$ は、正確な意味では $\mathbf{V}$ [@jech2003, Chapter 18] に近いということになります。この本ではそれを使用している証拠はありません。

::: check chk:msbl-reals-of-l
1. @thm:msbl-reals-of-l の証明では、なぜ通常の下向きのレーベンハイム・スコレムの定理が役に立たないのでしょうか? $X \cap P$ が可算であるような $X$ を与えます。
2. $\mathfrak{A} = (L_\kappa, \in)$ とし、$P$ を $\kappa$ より下のすべての順序数のセットとします。この $P$ の補題にある $\mathfrak{B}$ はありますか?どこで証明が失敗しているのでしょうか？
3. $0^\#$ が存在する場合、$\aleph_\omega^{\mathbf{V}}$ は $\mathbf{L}$ の通常の基数ですか? $\mathbf{V}$ で単数形なのに、どうしてこれが起こるのでしょうか?
:::
