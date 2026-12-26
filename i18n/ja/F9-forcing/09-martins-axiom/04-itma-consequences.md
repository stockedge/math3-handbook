---
title: ツリー、製品、コード
---

公理のさらに 3 つの結果は集合論自体に属します。最初の 2 つは、$\mathbf{V} = \mathbf{L}$ の場合に存在するオブジェクトを除外します。 3 番目は枢機卿の累乗を計算します。

## サスリンラインなし

セクション 3.7 では、原則 ◊ によって Suslin ツリーが生成され、Suslin ラインが生成されました。このような木自体が ccc とのポーズであり、これで終わりです。

::: theorem thm:itma-suslin (MA とサスリンの仮説)
$\mathrm{MA}(\aleph_1)$ が true の場合、Suslin ラインはありません。したがって、サスリンの仮説は真実です。
:::

::: proof
Suslin ラインがあると仮定します。 @thm:gchl-suslin-line には Suslin ツリーがあり、@lem:gchl-normal-tree には通常の Suslin ツリー $T$ があります。これを逆さまにします。ツリー内で $s = t$ または $s$ が $t$ より上にある場合に限り、$\mathbb{P}_T$ を順序 $s \le t$ のセット $T$ とします。根が最大の条件です。 2 つのノードは、ツリー内で比較可能な場合に限り、共通の拡張子を持ちます。以下のノードについては、特定のノードがチェーンを形成します。したがって、ポセットのアンチチェーンはツリーのアンチチェーンであり、$\mathbb{P}_T$ には ccc があります。

$\alpha < \omega_1$ の場合、$D_\alpha$ を少なくとも $\alpha$ の高さのノードのセットとします。 $T$ は正常であるため、各ノードには上位の各レベル (@def:gchl-normal-tree) にノードがあります。つまり、$D_\alpha$ は密集しています。 $\mathrm{MA}(\aleph_1)$ には、これらすべての $\aleph_1$ セットを満たすフィルター $G$ があります。 $G$ の任意の 2 つの要素は互換性があるため、$G$ は $T$ のチェーンになります。任意に大きい可算高さのノードがあるため、数えられません。しかし、サスリンの木には数え切れないほどの鎖はありません。これは矛盾です。
:::

## 対応条件が豊富

ccc ポーズセットの不可算セットには、2 つの互換性のある条件が含まれています。 $\mathrm{MA}(\aleph_1)$ には、ペアごとに互換性のある条件が数え切れないほど含まれています。指定された条件を数え切れないほど含むフィルターが必要です。そのためには、私たちは正しい場所、つまり家族との連絡を決して失わない一定の条件の下で始めなければなりません。

::: lemma lem:itma-often (両立する条件)
$\mathbb{P}$ に ccc を持たせ、$(p_\alpha)_{\alpha < \omega_1}$ を条件のファミリーとします。次に、各 $q \le p_\beta$ が数え切れないほど多くの $\alpha$ の $p_\alpha$ と互換性があるような $\beta < \omega_1$ があります。
:::

::: proof
そのような $\beta$ が存在しないと仮定します。次に、各 $\beta < \omega_1$ に対して、数えられるほど多くの $\alpha$ に対してのみ $p_\alpha$ と互換性のある $q_\beta \le p_\beta$ が存在します。したがって、次のような $h(\beta) < \omega_1$ があります。
$$ q_\beta \perp p_\alpha \quad \text{for all } \alpha \ge h(\beta) . $$ {#eq:itma-lost}
再帰によって $\xi < \omega_1$ の $\beta_\xi$ を選択します。$\beta_\xi$ を、各 $\eta < \xi$ の少なくとも $h(\beta_\eta)$ である最小順序数とします。これは可算順序数です。 $\eta < \xi$にしましょう。 @eq:itma-lost では、$q_{\beta_\eta}$ は $p_{\beta_\xi}$ と互換性がなく、より強力な条件の $q_{\beta_\xi}$ とも互換性がありません。したがって、条件 $q_{\beta_\xi}$ と $\xi < \omega_1$ はペアとして互換性がありません。条件はそれ自体と互換性があるため、それらはペアごとに異なります。したがって、それらは数え切れないほどのアンチチェーンを形成します。これは CCC と矛盾します。
:::

::: lemma lem:itma-knaster (数え切れないほど多くの適合条件)
$\mathrm{MA}(\aleph_1)$ と仮定します。 $\mathbb{P}$ に ccc を持たせ、$(p_\alpha)_{\alpha < \omega_1}$ を条件のファミリーとします。次に、$\mathbb{P}$ にはフィルター $G$ があり、すべての $\alpha \in K$ には $p_\alpha \in G$ を含む数えられない $K \subseteq \omega_1$ があります。特に、$p_\alpha$ と $\alpha \in K$ はペアで互換性があります。
:::

::: proof
@lem:itma-often と同様に $\beta$ をとり、最大条件 $p_\beta$ を持つ $\mathbb{Q} = \{q \in \mathbb{P} : q \le p_\beta\}$ とします。 $\mathbb{Q}$ の 2 つの要素の共通拡張が $\mathbb{Q}$ にあります。つまり、$\mathbb{Q}$ には ccc があります。 $\gamma < \omega_1$の場合は
$$ D_\gamma = \{q \in \mathbb{Q} : q \le p_\alpha \text{ for some } \alpha \ge \gamma\} . $$
各 $q \in \mathbb{Q}$ は、一部の $\alpha \ge \gamma$ については $p_\alpha$ と互換性があり、共通の拡張子は $D_\gamma$ にあります。したがって、$D_\gamma$ は $\mathbb{Q}$ に密集しています。 $\mathrm{MA}(\aleph_1)$ には、それぞれの $D_\gamma$ を満たすフィルター $H$ が $\mathbb{Q}$ 上にあります。 $G$ を、$H$ の一部の要素を上回る $\mathbb{P}$ のすべての条件のセットとする。 $\mathbb{P}$のフィルターです。セット $K = \{\alpha : p_\alpha \in G\}$ には、各 $\gamma < \omega_1$ の順序数 $\alpha \ge \gamma$ が含まれるため、不可算です。
:::

これはセクション 7.6 の約束を守ります。$\mathrm{MA}(\aleph_1)$ では、ccc を持つ各ポーズセットは Knaster プロパティ (@def:pcar-knaster) を持ちます。したがって、このような 2 つのポセットの積は安全です。

::: theorem thm:itma-product (MAと製品)
$\mathrm{MA}(\aleph_1)$ と仮定します。 $\mathbb{P}$ と $\mathbb{Q}$ に ccc がある場合、$\mathbb{P} \times \mathbb{Q}$ には ccc があります。
:::

::: proof
$\alpha < \omega_1$で$(p_\alpha, q_\alpha)$を商品の条件とします。そのうちの 2 つが互換性があることを示します。 @lem:itma-knaster によって、$p_\alpha$ と $\alpha \in K$ がペアで互換性があるような数え切れない $K \subseteq \omega_1$ が存在します。 $\mathbb{Q}$にはcccがあるので、$K$には$\alpha \ne \beta$があり、$q_\alpha$と$q_\beta$は互換性があります。 （$q_\alpha = q_\beta$の場合も同様です。）したがって、$(p_\alpha, q_\alpha)$と$(p_\beta, q_\beta)$は互換性があります。
:::

MA がなければ、これは失敗する可能性があります。 $T$ が通常の Suslin ツリーの場合、$\mathbb{P}_T \times \mathbb{P}_T$ には ccc (@prop:pcar-suslin-square) がありません。したがって、定理は @thm:itma-suslin の 2 番目の証明を与えます。

## ほぼ素な集合

サイズ $\aleph_1$ のセットにはサブセットがいくつありますか? $2^{\aleph_1}$ がありますが、これは少なくとも $2^{\aleph_0}$ です。 $\mathrm{MA}(\aleph_1)$ では 2 つの数値が等しいことがわかります。このために、$\omega_1$ の各サブセットを $\omega$ の *1* サブセットによってコーディングします。このコードでは、互いにほとんど一致しない自然数の無限セットのファミリーを使用します。

::: definition def:itma-almost-disjoint (ほぼバラバラの家族)
$C$ を可算集合とする。 $C$ 上の **ほぼ素なファミリー** は、$C$ の無限サブセットのセット $\mathcal{A}$ であり、$A \cap B$ は $\mathcal{A}$ 内のすべての $A \ne B$ に対して有限になります。
:::

可算集合のペアごとに *互いに素な* 空でない部分集合のファミリーは可算です。ほとんどバラバラの家族でも、はるかに大きな家族になることもあります。

::: lemma lem:itma-branches (二分木の枝)
$\omega$ 上には、サイズ $2^{\aleph_0}$ のほぼばらばらのファミリがあります。
:::

::: proof
$C = 2^{<\omega}$ を 0 と 1 のすべての有限シーケンスのセットとする。 $x \in 2^\omega$の場合は
$$ A_x = \{x \restriction n : n \in \omega\} , $$
$x$ がバイナリ ツリー内に作成する分岐。それは無限です。 $x \ne y$ とし、$k$ を $x(k) \ne y(k)$ で 1 位とします。次に、$n \le k$ の場合に限り、$x \restriction n = y \restriction n$ になります。したがって、$A_x \cap A_y$ には正確に $k + 1$ 要素があります。セット $C$ は可算であり、$C$ から $\omega$ への 1 対 1 マップは、ファミリーを $\omega$ に運びます。
:::

@fig:itma-almost-disjoint は、このファミリーの 2 人のメンバーを示しています。

::: figure fig:itma-almost-disjoint {fig=f9-itma-almost-disjoint width=0.9}
二分木の 2 つの枝。これらには、$\emptyset$、$0$、$01$ という 3 つのノードが共通しています。 2 つのシーケンスが異なる最初の場所以降、共通のノードはありません。
:::

ここで、$\mathcal{A}$ を $C$ 上のほぼ独立したファミリーとし、$X \subseteq C$ とします。集合 $X$ は、家族を 2 つの部分、つまり $X$ が有限集合内で出会うメンバーとその他の部分に分割します。したがって、$X$ はサブセットのコードです
$$ \mathcal{A}_X = \{A \in \mathcal{A} : A \cap X \text{ is finite}\} $$ {#eq:itma コード}
$\mathcal{A}$の。

::: example ex:itma-ones (手書きのコード)
$\mathcal{A}$ をすべての分岐 $A_x$ のファミリーとし、$X$ を最後のエントリが $1$ である有限シーケンスのセットとする。ノード $x \restriction (n + 1)$ は、$x(n) = 1$ の場合に限り、$X$ 内にあります。したがって、$x$ の数が有限である場合に限り、$A_x \cap X$ は有限になります。 1 つのセット $X$ は、$2^{\aleph_0}$ のうちの可算な分岐セットをコード化します。 @fig:itma-coding では、左端のブランチはどこにも $X$ と交わらず、右端のブランチは 2 番目のノード以降 $X$ 内にあります。
:::

::: figure fig:itma-coding {fig=f9-itma-coding width=0.95}
$1$ で終わるノードのセット $X$。塗りつぶされた正方形として描画されます。 $000\dots$ のブランチは $X$ と一致せず、$1000\dots$ のブランチは 1 回一致します。 $0101\dots$ と $111\dots$ のブランチは、無限に何度も $X$ と出会います。
:::

$\mathcal{A}$ のどのサブセットにコードがありますか? $\mathcal{A}$ に $2^{\aleph_0}$ メンバーがある場合、すべてではありません。$2^{\aleph_0}$ セット $X$ のみがあり、$\mathcal{A}$ にはさらに多くのサブセットがあります。小規模な家族の場合、MA は各サブセットにコードを与えます。

::: theorem thm:itma-almost-disjoint (ほぼばらばらのコーディング)
無限基数 $\kappa$ に対して $\mathrm{MA}(\kappa)$ を想定します。

1. $\mathcal{A}$ を $\omega$ と $|\mathcal{A}| \le \kappa$ 上のほぼ独立したファミリーとし、$\mathcal{B} \subseteq \mathcal{A}$ とします。次に、$X \cap A$ が各 $A \in \mathcal{B}$ に対して有限であり、$X \cap A$ が各 $A \in \mathcal{A} \setminus \mathcal{B}$ に対して無限となるようなセット $X \subseteq \omega$ があります。
2. $2^\kappa = 2^{\aleph_0}$。
:::

::: proof
*パート 1.* 条件は $(s, F)$ のペアです。ここで、$s$ は $\omega$ の有限サブセットであり、$F$ は $\mathcal{B}$ の有限サブセットです。 $s$ セットは $X$ の一部です。セット $F$ は約束です。$X$ の新しい要素は $F$ のメンバーには含まれません。したがって、次の場合は $(s', F') \le (s, F)$ にしましょう
$$ s \subseteq s', \qquad F \subseteq F', \qquad (s' \setminus s) \cap B = \emptyset \text{ for each } B \in F . $$
これは帰納的かつ推移的な関係であり、$(\emptyset, \emptyset)$ が最大の条件です。

*ccc.* 条件 $(s, F \cup F')$ は、$(s, F)$ および $(s, F')$ を拡張します。可算多くの有限集合 $s$ しか存在しません。つまり、ポセットには ccc が付いています。

*密集合。* $B \in \mathcal{B}$ の場合、$D_B$ を $(s, F)$ と $B \in F$ の条件の集合とします。 $(s, F \cup \{B\}) \le (s, F)$以降は密です。 $A \in \mathcal{A} \setminus \mathcal{B}$ および $n \in \omega$ の場合、$E_{A, n}$ を、$s \cap A$ が $n$ より大きい要素を持つ条件 $(s, F)$ のセットとします。それも濃いです。 $(s, F)$ が与えられると、$A \ne B$ 以降、集合 $A \cap B$ は有限個の $B \in F$ のそれぞれに対して有限になります。したがって、無限集合 $A$ には、$B \in F$ にも $s$ にもない要素 $k > n$ があります。次に、$(s \cup \{k\}, F) \le (s, F)$ は $E_{A, n}$ にあります。

*コード。* これらは最大でも $\kappa$ 密集合です。 $G$ をそれらすべてを満たすフィルターとし、$X$ をすべての $s$ と $(s, F) \in G$ の和集合とします。 $A \in \mathcal{A} \setminus \mathcal{B}$ の場合、セット $E_{A, n}$ のため、$X \cap A$ は無限になります。 $B \in \mathcal{B}$にしましょう。 $B \in F$付きの$(s, F) \in G$もあります。私たちは$X \cap B \subseteq s$を主張します。 $k \in X \cap B$ とします。$k \in s'$ と $(s', F') \in G$ を言います。 $(s'', F'') \in G$ を $(s, F)$ と $(s', F')$ の共通拡張子とします。次に$k \in s''$。 $B \in F$ 以降、$s'' \setminus s$ の要素は $B$ にはありません。ということで$k \in s$。

*パート 2.* @prop:itma-bounds による $\kappa < 2^{\aleph_0}$ があります。したがって、@lem:itma-branches によって、$\omega$ 上には、正確に $\kappa$ メンバーを含むほぼ切り離されたファミリー $\mathcal{A}$ が存在します。パート 1 により、@eq:itma-code のマップ $X \mapsto \mathcal{A}_X$ は $\mathcal{P}(\omega)$ から $\mathcal{P}(\mathcal{A})$ *上に*なります。ということで$2^\kappa \le 2^{\aleph_0}$。反対方向は$\aleph_0 \le \kappa$です。
:::

::: corollary cor:itma-regular (MA の下での継続)
$\mathrm{MA}$ と仮定します。次に、無限基数 $\kappa < 2^{\aleph_0}$ ごとに $2^\kappa = 2^{\aleph_0}$ が生成され、$2^{\aleph_0}$ が通常の基数になります。
:::

::: proof
最初の部分は定理です。 $\kappa = \operatorname{cf}(2^{\aleph_0})$とし、$\kappa < 2^{\aleph_0}$とする。次に、$2^\kappa = 2^{\aleph_0}$、つまり $\operatorname{cf}(2^\kappa) = \operatorname{cf}(2^{\aleph_0}) = \kappa$ です。ただし、@cor:cof-cof-powerによる$\operatorname{cf}(2^\kappa) > \kappa$。これは矛盾です。
:::

したがって、MA は、セクション 6.5 の方法で許可されている値 $2^{\aleph_0} = \aleph_{\omega_1}$ を除外します。

::: pitfall
$\mathcal{A}$ のサブセット $\mathcal{B}$ ごとに 1 つのポーズセットがあり、MA を 1 回使用すると 1 つのコードが得られます。すべての $\mathcal{B}$ に対して同時に機能するフィルターを求めることはありません。
:::

::: check chk:itma-consequences
1. @thm:itma-almost-disjoint のポーズでは、$B_0 \in \mathcal{B}$ を偶数の集合とします。 $(\{1\}, \{B_0\})$と$(\{1, 4\}, \emptyset)$には互換性がありますか?そして2番目の代わりに$(\{1, 3\}, \emptyset)$？
2. $x = 0011000\dots$ と $y = 0010111\dots$ の $A_x \cap A_y$ には要素がいくつありますか?
3. $T$ が正常であるという @thm:itma-suslin の証明はどこで使用されますか?
4. $\mathrm{MA}(\aleph_1)$ と仮定します。 $\operatorname{Fn}(\omega_1, \omega_1)$ の $\aleph_1$ 条件の各ファミリーには、数え切れないほど多くのペアごとに互換性のある条件が含まれていますか?
:::
