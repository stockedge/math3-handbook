---
title: 強制と階層
---

測定可能な基数が $\mathbf{V} = \mathbf{L}$ かどうかを決定します。 CHも決まるのか？ 1947 年にクルト ゲーデルは、この種の新しい公理が [@godel1947] を実現できることを期待しました。測定可能な枢機卿にとって、答えはコーエンの研究の直後にアズリエル・レヴィとロバート・ソロベイ [@levysolovay1967] から得られましたが、それはノーです。その理由は、CH は小さなセットに関するステートメントであり、小さなポセットで変更できるためです。

## 小さな力で大きな枢機卿を維持

::: theorem thm:msbl-levy-solovay (レヴィとソロベイ)
$M$ を ZFC の可算推移モデルとする。 $\kappa$ を $M$ の可測基数とし、$\mathbb{P} \in M$ を $M$ の $|\mathbb{P}| < \kappa$ を持つポセットとします。 $G$ を $M$ ではなく $\mathbb{P}$ でジェネリックにします。したがって、$\kappa$ は $M[G]$ の可測基数になります。
:::

::: proof
これはこのセクションの最も難しい証明です。最初に読むときはスキップできます。

$U \in M$ を、$M$ の $\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルターとします。 $M[G]$ では、セット $\kappa$ は新しいサブセットを持つことができるため、おそらく $U$ にはウルトラフィルターはありません。 $U$ が生成するフィルターを使用します。 $M[G]$ で
$$ W = \{X \subseteq \kappa : A \subseteq X \text{ for some } A \in U\} . $$ {#eq:msbl で生成された}
次に、$\kappa \in W$ と $\emptyset \notin W$、および $W$ はスーパーセットと有限交差の下で閉じられます。 $U$ の各セットは無限であるため、$W$ には 1 つの要素を持つセットは含まれません。

*$W$ はウルトラフィルターです。* $X \in M[G]$ と $X \subseteq \kappa$ を、$\tau$ を $X$ の名前とします。 $p \in \mathbb{P}$の場合は
$$ A^1_p = \{\xi < \kappa : p \Vdash \check{\xi} \in \tau\}, \qquad A^0_p = \{\xi < \kappa : p \Vdash \check{\xi} \notin \tau\} . $$ {#eq:msbl 決定}
@thm:fnam-definability により、マップ $p \mapsto (A^0_p, A^1_p)$ は $M$ にあります。 $M$ で集合を示します。
$$ D = \{p \in \mathbb{P} : A^0_p \in U \text{ or } A^1_p \in U\} $$
濃いです。 $q \in \mathbb{P}$ にしましょう。各 $\xi < \kappa$ の @cor:fnam-rules によって、ステートメント $\check{\xi} \in \tau$ を決定する $r \le q$ が存在します。それで
$$ \kappa = \bigcup_{r \le q} (A^0_r \cup A^1_r) . $$
これは最大でも $2 \cdot |\mathbb{P}|$ セットの結合です。 $\kappa$ は無限基数であるため、これは $\kappa$ よりも少なくなります。したがって、セットの 1 つは $U$ にあり、その $r \le q$ は $D$ にあります。 $G$は汎用品なので$p \in G \cap D$もございます。 $A^1_p \in U$であれば、真理定理(@thm:fnam-truth)により$A^1_p \subseteq X$、そして$X \in W$となります。 $A^0_p \in U$の場合は$A^0_p \subseteq \kappa \setminus X$、$\kappa \setminus X \in W$となります。

*$W$ は、$\kappa$ よりも少ない交差点で閉じられています。* $M[G]$ では、$\alpha < \gamma$ に対して $\gamma < \kappa$ と $X_\alpha \in W$ を使用します。 $M[G]$ の選択により、$g(\alpha) \subseteq X_\alpha$ を備えた関数 $g : \gamma \to U$ があります。 $\dot{g}$ を $g$ の名前とし、$p_0 \in G$ を $\dot{g}$ が $\check{\gamma}$ から $\check{U}$ までの関数であることを強制法します。 $M$ では $g$ は見つかりませんが、その値の候補はほとんど見つかりません。 $M$ で
$$ \mathcal{A} = \{A \in U : p \Vdash \dot{g}(\check{\alpha}) = \check{A} \text{ for some } p \le p_0 \text{ and } \alpha < \gamma\} . $$
特定の $p$ および $\alpha$ に対して、そのような $A$ (@lem:fnam-decide) は最大 1 つです。したがって、$\mathcal{A}$ には最大でも $|\mathbb{P}| \cdot |\gamma| < \kappa$ 要素しかありません。 $U$ は $M$ で $\kappa$-complete であるため、集合 $A^* = \bigcap \mathcal{A}$ は $U$ にあります。真実の定理により、各 $\alpha < \gamma$ は $g(\alpha) \in \mathcal{A}$ になります。つまり、$\alpha < \gamma$、および $\bigcap_{\alpha < \gamma} X_\alpha \in W$ ごとに $A^* \subseteq g(\alpha) \subseteq X_\alpha$ になります。

*$\kappa$ は、$M[G]$ の不可算基数です。* $M[G]$ で、$\kappa$ と一部の $\gamma < \kappa$ の間に全単射がある場合、$\kappa$ は、1 つの要素を持つ $\gamma$ セットの和集合になります。これらのセットの補数は $W$ にあり、最後のステップに対して空の交差があります。したがって、$\kappa$ は枢機卿であり、$\omega$ よりも大きくなります。
:::

したがって、小さなポセットには $\kappa$ が表示されません。プルーフでは $\kappa$ を条件ごとに 1 つの部分にカットし、限外フィルターがその部分の 1 つを選択します。

::: corollary cor:msbl-ch (測定可能な基数はCHを決定しません)
「測定可能な基数が存在する」という公理を伴う ZFC が矛盾しない場合、次の 2 つの理論も矛盾しません。

1. 「測定可能な枢機卿がいる」とCHを持つZFC;
2. 「測定可能な枢機卿がいる」という ZFC と CH の否定。
:::

::: proof
$\kappa$を$M$で計測可能とする。 @thm:msbl-inaccessibleでは$M$ではアクセスできません。理論 1 については、$\operatorname{Fn}(\omega_1, 2, \omega_1)^M$ を考えてください。 $M$ には $2^{\aleph_0} < \kappa$ 要素があり、@thm:cnch-force-ch による $M[G]$ には CH が true です。理論 2 については、$\operatorname{Fn}(\omega_2 \times \omega, 2)^M$ を考えてください。 $\aleph_2 < \kappa$ 要素があり、@thm:cnch-not-ch による $M[G]$ の CH は false です。 @thm:msbl-levy-solovayでは$\kappa$、$M[G]$ではどちらの場合も測定可能です。

モデルから一貫性へのステップは @thm:fnam-consistency であり、基礎理論 ZFC と、セクション 5.8 でその定理の後に説明されているように「測定可能な基数がある」ことが前提となります。
:::

同様に、測定可能な基数は、たとえ一貫していても、$2^{\aleph_0} = \aleph_5$ と一貫しています。

## より大きな枢機卿

基本的な埋め込みは一般的なレシピを提供します。クリティカルポイント $\kappa$ を持つ埋め込み $j : \mathbf{V} \to M$ を要求し、$M$ が $\mathbf{V}$ に近いことを要求します。測定可能な基数は $V_{\kappa + 1} \subseteq M$ であり、一般にこれ以上のものはありません。

::: definition def:msbl-large (強い、ウッディン、そして超コンパクトな枢機卿)
すべての埋め込みは、推移的クラスへのユニバースの基本的な埋め込みです。

1. 各順序数 $\lambda$ に対して、$\operatorname{crit}(j) = \kappa$、$j(\kappa) > \lambda$、および $V_\lambda \subseteq M$ を含む $j : \mathbf{V} \to M$ が存在する場合、$\kappa$ は *強力な基数* です。
2. $\delta$ が枢機卿の場合、$\delta$ は **Woodin 枢機卿** であり、各 $f : \delta \to \delta$ には、すべての $\alpha < \kappa$ に対して $f(\alpha) < \kappa$ を含む $\kappa < \delta$ と、$\operatorname{crit}(j) = \kappa$ および $V_{j(f)(\kappa)} \subseteq M$ を含む $j : \mathbf{V} \to M$ が存在します。
3. $\kappa$ は、$\lambda \ge \kappa$ ごとに、$\operatorname{crit}(j) = \kappa$ および $j(\kappa) > \lambda$ を含む $j : \mathbf{V} \to M$ があり、$M$ の要素の各シーケンス $(a_\alpha)_{\alpha < \lambda}$ が $M$ 内にある場合、**超コンパクト基数**です。
:::

「$j$がある」はクラスについて話します。測定可能な基数に関しては、限外フィルターおよび限外フィルターのシステムについて表す同等の形式があり、これらはセット [@kanamori2003] です。超小型枢機卿はそれぞれ強い。各超小型枢機卿はウッディン枢機卿でもあり、その下に多数のウッディン枢機卿が存在します。 Woodin 基数はそれ自体が測定可能である必要はありませんが、その下に多くの測定可能な基数があります。

特異基数仮説の失敗の背後には大きな基数も存在します (セクション 8.8)。メナヘム・マジドールは超小型枢機卿を搭載したモデルからスタートし、強力な限界枢機卿である$\aleph_\omega$と$2^{\aleph_\omega} > \aleph_{\omega + 1}$ [@magidor1977]を搭載したモデルを手に入れた。 2 番目の論文では、より大きな基数を使用し、GCH は $\aleph_\omega$ [@magidor1977a] で初めて失敗しました。ここではいくつかの大型枢機卿が必要です。 $\mu$ が $2^\mu > \mu^+$ を持つ特異な強い極限基数である場合、可測基数 [@mitchell1992] を持つ内部モデルが存在します。

レシピはどこまでできるでしょうか？最良のケースは $M = \mathbf{V}$ です。ケネス・クーネンはそれが不可能であることを証明しました。

::: theorem thm:msbl-kunen (クネン)
重要な基本的な埋め込み $j : \mathbf{V} \to \mathbf{V}$ はありません。
:::

@def:msbl-embedding のように、式によって定義される $j$ の場合、これは ZFC のスキーマです。 [@kunen1971] の定理の方が強力です。 $j$ に言及する式に置き換えの公理を使用できる場合、定義のないクラスも含めて、任意のクラス $j$ が許可されます。 @exr:msbl-kunen は、この形式の証明を導きます。この形式の既知の証明はすべて選択公理を使用します。式で定義される $j$ の場合、ZF は [@suzuki1999] で十分です。定義のないエンベディングが ZF のモデルに否応なく存在できるかどうかは不明です。

## ステップによって何が決まるのか

@fig:msbl-hierarchy ははしごを示し、表には最初の結果がリストされています。 *射影* 集合は、有限個の射影と補数によって空間 $\mathbb{R}^n$ のボレル集合から得られる集合です。第 11 章ではそれらを定義し、勝負が決まるとはどういうことかを述べています。クラス $\mathbf{L}(\mathbb{R})$ は、@def:cstr-relative のクラスです。

::: figure fig:msbl-hierarchy {fig=f9-msbl-hierarchy width=0.9}
この章の大型枢機卿の梯子。各ステップの左側にはその名前があり、右側にはそのステップが示す内容が 1 つずつ表示されます。仮説は段階を経るごとに強くなっていきます。頂上にはクネンの壁があります。
:::

::: example ex:msbl-ladder (レアルに対する最初の結果)

|仮説 |結果 |ソース |
| --- | --- | --- |
|モデル内のアクセスできない枢機卿 | ZFC の別のモデル。各射影集合はルベーグ可測です。 [@solovay1970] |
| 1 つの測定可能な基数 | $\mathbf{L}$ には数えられるほど多くの実数しかありません。 @thm:msbl-reals-of-l |
| 1 つの測定可能な基数 |分析セットを使用した各ゲームが決定されます。 [@martin1970] |
|無限に多くのウッデ​​ィン枢機卿 |各射影ゲームが決定される | [@martinsteel1989] |
|超小型カーディナル 1 台 | $\mathbf{L}(\mathbb{R})$ の実数の各集合はルベーグ可測です | [@shelahwoodin1990] |

最初の行は一貫性に関するステートメントです。つまり、指定されたモデルから新しいモデルを強制法的に構築します。他の行は $\mathbf{V}$ の定理です。小さな強制法によりすべての [@kanamori2003] が保存されるため、表内の仮説はいずれも CH を決定しません。
:::

非常に大きな枢機卿は、実数が単純な定義を持っている場合、実数についての自然な記述を決定します。 CH は実数の「すべて」の集合について話しますが、そこではこのリストの主要な基数は沈黙しています。

## HOD、Ultimate L、および厳格なカージナルス

この最後の部分では、未解決の質問について報告します。 2026 年 12 月 25 日に情報源を確認しました。

$\mathbf{L}$ は測定可能な基数としては小さすぎます。また、$\mathbf{L}[U]$ には 1 つしかありません。 $\mathbf{L}$ のように見え、$\mathbf{V}$ に近く、$\mathbf{V}$ が持つすべての大きな基数を備えた内部モデルはありますか? W. Hugh Woodin のプログラムは、*Ultimate L* [@woodin2017] と呼ばれるそのようなモデルを検索します。 @thm:cstr-hodのクラス$\mathbf{HOD}$に接続されています。 Woodin は二分法を証明しました。拡張可能と呼ばれる十分に大きな基数を超えると、$\mathbf{HOD}$ は $\mathbf{V}$ に近いか、遠いかのどちらかです。彼の *HOD 予想* は、大まかに言えば、このような枢機卿を含む ZFC が最初のケースを証明すると述べています。開いています。

2024 年に、フアン P. アギレラ、ジョアン バガリア、フィリップ リュッケは *厳密な枢機卿* [@aguilerabagarialucke2024] を定義しました。彼らは、厳密な基数は $\mathbf{V} \ne \mathbf{HOD}$ を意味すると述べています。彼らはまた、拡張可能な基数の上にある厳密な基数が二分法の 2 番目のケースを与えるとも述べています。したがって、そのような基数のペアを持つ ZFC が矛盾しない場合、HOD 予想は誤りになります。彼らは、選択公理に矛盾する ZF のいくつかの大きな基数の一貫性から、この理論の一貫性を証明します。それらが一貫しているかどうかは誰にもわかりません。この論文はプレプリントであり、arXiv 上のそのページには、我々がチェックした時点ではジャーナルがありませんでした。

::: check chk:msbl-hierarchy
1. @thm:msbl-levy-solovay の証明で、崩壊 $\operatorname{Fn}(\omega, \kappa)$ で失敗するステップはどれですか?
2. $\kappa$を$M$で計測可能とする。 $n \ge 1$にしましょう。 2 つの汎用拡張を次々に使用して、$M$ から $\kappa$ が測定可能なモデルと $2^{\aleph_0} = \aleph_n$ に到達できることを示します。
3. $\kappa$ を強力な枢機卿にしましょう。 $\lambda = \kappa + 2$ を使用して、$\kappa$ の下に測定可能な基数があることを示します。
4. $j : \mathbf{V} \to M$ を $\kappa$ の限外フィルターの埋め込みとします。超小型基数の定義の中で、$j$ が $\lambda = \kappa$ に対して満たす条件はどれですか? $\lambda = \kappa^+$は満たしていますか？
:::
