---
title: 基本的な埋め込み
---

最後のセクションは、クラス $M$ およびマップ $j : \mathbf{V} \to M$ の限外フィルターから作成されました。ここでは、そのような地図自体を研究します。 $j$ と限外フィルターには $\kappa$ に関する同じ情報があり、多くの場合 $j$ の方が使いやすいことがわかります。

## 埋め込みと最初に移動された順序数

::: definition def:msbl-embedding (宇宙の基本的な埋め込み)
$M$ を推移クラス、$j : \mathbf{V} \to M$ をクラス関数とします。どちらもパラメーターを含む数式で与えられます。各式が $\varphi$ であり、すべてのセットが $x_1, \dots, x_n$ である場合、$j$ を $M$ への**ユニバースの基本的な埋め込み**と呼びます。
$$ \varphi(x_1, \dots, x_n) \iff \varphi^M(j(x_1), \dots, j(x_n)) . $$ {#eq:msbl-基本-一般}
それがアイデンティティでなければ、それは*重要*です。 **基本的な埋め込みの重要なポイント** $j$ は、$j(\alpha) \ne \alpha$ を持つ最小順序の $\alpha$ です。 $\operatorname{crit}(j)$ と書きます。
:::

「式ごとに」というのがこれをスキーマとします。このような $j$ が存在すると言うときは、常に明確なものを意味するか、有限の数式 $\varphi$ だけを使用してそう言うことになります。式 $x = y$ と $x \in y$ は、$j$ が単射的であり、$j(x) \in j(y)$ の場合にのみ $x \in y$ であることを示しています。ただし、イメージ $j(x)$ には、通常、$y \in x$ のセット $j(y)$ よりも多くの要素が含まれています。

::: lemma lem:msbl-critical (最初に移動された序数があります)
$j : \mathbf{V} \to M$ を宇宙の基本的な埋め込みとします。

1. $j(\alpha)$ は順序数であり、各順序数 $\alpha$ の $j(\alpha) \ge \alpha$ です。したがって、$M$ にはすべての順序数が含まれます。
2. $j$ が自明でない場合、順序数 $\alpha$ の場合は $j(\alpha) > \alpha$ になります。
3. $\operatorname{crit}(j) = \kappa$ の場合、$x \in V_\kappa$ ごとに $j(x) = x$。
:::

::: proof
「$\alpha$ は順序数」は $\Delta_0$ 式なので、$j(\alpha)$ は @thm:absm-delta-zero による順序数です。ある順序数が $j(\alpha) < \alpha$ であり、そのような最小の順序数が $\alpha$ であるとします。 $j$ を $j(\alpha) < \alpha$ に適用すると、$j(j(\alpha)) < j(\alpha)$ が得られます。したがって、$j(\alpha)$ は同じ種類のより小さい順序数であり、矛盾しています。これで、$\alpha \le j(\alpha) \in M$ は $\alpha \in M$ になります。

パート 2 と 3 では、$\theta$ を順序数にして、各 $\alpha < \theta$ が $j(\alpha) = \alpha$ になるようにします。 $\theta$以下のランクの$x$は全てのセットに$j(x) = x$を示します。これが偽の場合、$x$ を最低ランク $\rho$ の反例とします。要素別では、$j(x)$ は $M$ のランク $j(\rho) = \rho$ を持ち、内部モデル $M$ (@thm:absm-recursion) のランクは絶対です。したがって、$x$ と $j(x)$ のすべての要素は $\rho$ より下のランクを持ち、$j$ はそれらを移動しません。 $y \in x$ の場合は、$y = j(y) \in j(x)$ になります。 $z \in j(x)$ の場合、$j(z) = z \in j(x)$ が得られるため、$z \in x$ になります。したがって、$j(x) = x$、矛盾します。 $j$ が順順序数を移動しない場合、これはすべての $\theta$ に当てはまり、$j$ が恒等になります。
:::

## 限外フィルターから包埋、そしてその逆へ

$\kappa$ を測定可能とし、$U$ を $\kappa$ 上の非主 $\kappa$ 完全限外フィルターとします。 $M$ と $j$ を $S = \kappa$ のセクション 10.4 のクラスとマップとする。したがって、ドメイン $\kappa$ を持つ関数 $f$ の場合、$M$ の各要素は $[f]$ になります。 $\kappa$ の恒等関数として $\mathrm{id}$ と書きます。

::: proposition prop:msbl-identity (最初に移動された序数は κ です)
1. $\alpha < \kappa$、$\kappa \le [\mathrm{id}] < j(\kappa)$ ごとに $j(\alpha) = \alpha$。つまり、$\operatorname{crit}(j) = \kappa$。
2. $U$ は、$[\mathrm{id}] = \kappa$ の場合にのみ正常です。
3. $X \subseteq \kappa$ごとに、$[\mathrm{id}] \in j(X)$の場合のみ$X \in U$。
:::

::: proof
*パート 1.* $\alpha < \kappa$ の帰納法により $j(\alpha) = \alpha$ を示します。要素別 $\beta < \alpha$ の $j(\beta) \in j(\alpha)$。逆に$[f] \in j(\alpha)$にしましょう。次に、大規模セット内のすべての $\xi$ に対して $f(\xi) < \alpha$。このセットは、$f$ が定数値 $\beta < \alpha$ を持つ $|\alpha| < \kappa$ セットの和集合です。つまり、そのうちの 1 つは大きい、$[f] = j(\beta)$ です。したがって、$j(\alpha) = \{j(\beta) : \beta < \alpha\} = \{\beta : \beta < \alpha\} = \alpha$。

各 $\alpha < \kappa$ のセット $\{\xi < \kappa : \alpha < \xi\}$ は大きいため、$\alpha = j(\alpha) < [\mathrm{id}]$ になります。したがって、$\kappa \le [\mathrm{id}]$。そして、すべての $\xi$ に対する $\xi < \kappa$ は、$[\mathrm{id}] < j(\kappa)$ になります。

*パート 2.* $[\mathrm{id}]$ の下の順序数は、大規模なセットの $f(\xi) < \xi$ を含む関数 $f : \kappa \to \kappa$ の $[f]$ です。このような $f$ は、一部の $\gamma < \kappa$、つまり $[f] < \kappa$ に対して $[f] = j(\gamma) = \gamma$ である場合に限り、大規模なセットで定数となります。したがって、$U$ は、$[\mathrm{id}]$ より下の各順序数が $\kappa$ よりも小さい場合にのみ正常です。 $\kappa \le [\mathrm{id}]$ なので、これは $[\mathrm{id}] = \kappa$ を意味します。

*パート 3.* $\{\xi : \xi \in X\} \in U$ の場合に限り、@eq:msbl-brackets、$[\mathrm{id}] \in [c_X]$ によって。
:::

したがって、通常の限外フィルターの場合、恒等関数は $\kappa$ を表します。一般に、一部の $h : \kappa \to \kappa$ には $\kappa = [h]$ が使用されます。この $h$ は、すべての定数を上回る最小の関数であり、@thm:msbl-normal の証明からのものです。

::: theorem thm:msbl-embedding (測定可能な基数と埋め込み)
1. $U$ を、不可算基数 $\kappa$ 上の非主 $\kappa$ 完全限外フィルターとする。次に、セクション 10.4 の $U$ から定義された $j : \mathbf{V} \to M$ は、内部モデルへのユニバースの基本的な埋め込みであり、$\operatorname{crit}(j) = \kappa$ です。
2. 逆に、$j : \mathbf{V} \to M$ を推移クラスへのクラス関数とし、@eq:msbl-elementary-general がすべての $\Delta_0$ 式に対して true となるようにします。 $\alpha < \kappa$ および $j(\kappa) > \kappa$ のそれぞれが $j(\alpha) = \alpha$ であるとします。ここで、$\kappa$ は順序数で、$\kappa > \omega$ です。したがって、$\kappa$ は測定可能な基数であり、
$$ U_j = \{X \subseteq \kappa : \kappa \in j(X)\} $$ {#eq:msbl-ultrafilter-from-j}
$\kappa$ の通常の限外フィルターです。
:::

::: proof
パート 1 は @eq:msbl-elementary、@thm:msbl-ultrapower-wf、および @prop:msbl-identity のパート 1 です。

*パート 2.* アイデアは次のとおりです。順序数 $\kappa$ は $j(\kappa)$ の要素であり、$j(\alpha)$ と $\alpha < \kappa$ の形式ではありません。したがって、これは新しい点であり、$j(X)$ にこの点が含まれるかどうかを尋ねることによって、集合 $X$ を測定します。

$\Delta_0$ 式のみを使用します。@thm:absm-delta-zero は、$M$ と $\mathbf{V}$ で同じ意味です。したがって、$j$ は、$\Delta_0$ 定義を持つ各概念を尊重します。$j(X \cap Y) = j(X) \cap j(Y)$、$j(X \setminus Y) = j(X) \setminus j(Y)$、および $X \subseteq Y$ は、$j(X) \subseteq j(Y)$ を意味します。 $f$ がドメイン $A$ の関数である場合、$j(f)$ はドメイン $j(A)$ の関数であり、$a \in A$ の場合は $j(f)(j(a)) = j(f(a))$ です。

※$U_j$は限外フィルターです。※ $\kappa \in j(\kappa)$があるので$\kappa \in U_j$となります。セット $j(\emptyset) = \emptyset$ には $\kappa$ は含まれません。上記のルールは、$U_j$ がスーパーセットと交差の下で閉じていることを示しています。 $X \subseteq \kappa$ の場合、順序数 $\kappa$ は $j(X)$ と $j(\kappa \setminus X) = j(\kappa) \setminus j(X)$ のいずれかになります。つまり、$U_j$は限外フィルターです。 $\alpha < \kappa$の場合は$j(\{\alpha\}) = \{j(\alpha)\} = \{\alpha\}$があるので、$\{\alpha\} \notin U_j$となります。

*$U_j$ は、$\kappa$ よりも少ない交差点で閉じられます。* $\gamma < \kappa$ とし、$s$ をドメイン $\gamma$ と値 $X_\alpha = s(\alpha) \in U_j$ を持つ関数とします。 $X = \bigcap_{\alpha < \gamma} X_\alpha$にしましょう。したがって、$j(s)$ はドメイン $j(\gamma) = \gamma$ を持つ関数です。 $\alpha < \gamma$には$j(s)(\alpha) = j(s)(j(\alpha)) = j(X_\alpha)$があります。 「$X$ は $s$ の値の共通部分です」というステートメントは $\Delta_0$ です。ということで$j(X) = \bigcap_{\alpha < \gamma} j(X_\alpha)$。これらの各セットには $\kappa$ が含まれているため、$X \in U_j$ になります。

*$\kappa$ は不可算基数です。* そうでない場合は、$|\kappa| = \gamma < \kappa$、$\kappa$ は 1 つの要素を持つ $\gamma$ セットの和集合です。それらの補数は $U_j$ にあり、最後のステップに対して空の交差があります。したがって、$\kappa$ は基数であり、$\kappa > \omega$ 以降は数えられません。

※$U_j$が正常です。※ $f : \kappa \to \kappa$、$A = \{\alpha < \kappa : f(\alpha) < \alpha\} \in U_j$とします。次に、$j(A) = \{\alpha < j(\kappa) : j(f)(\alpha) < \alpha\}$ には $\kappa$ が含まれます。つまり$\gamma = j(f)(\kappa) < \kappa$。 $B = \{\alpha < \kappa : f(\alpha) = \gamma\}$にしましょう。次に$j(B) = \{\alpha < j(\kappa) : j(f)(\alpha) = j(\gamma)\}$、$j(\gamma) = \gamma$。つまり、$\kappa \in j(B)$と$B \in U_j$です。
:::

パート 2 の証明には、$\Delta_0$ 式の小さくて明確なリストが必要です。したがって、指定された定義式のペアに対して、この種のクラス $j$ が存在することは、集合論のステートメントとなります。この定理は、そのようなマップがどこから来たのかに関係なく、そのようなマップによって移動される最初の順序数は測定可能であると述べています。 @fig:msbl-embedding は思い出に残る写真です。

::: figure fig:msbl-embedding {fig=f9-msbl-embedding width=0.75}
ユニバース $\mathbf{V}$、内部モデル $M$、および埋め込み $j$。 $\kappa$ 以下では何も動きません。最初に移動された順序数は $\kappa$ で、$j(\kappa)$ はその上にあります。両方のクラスには、$\kappa$ までは同じランクのセットがあり、$\mathbf{V}$ にはそれ以上のセットがあります。
:::

## M は V にどれくらい近いですか?

$\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルター $U$ については、$M$ および $j$ に戻ります。

::: proposition prop:msbl-closure (長さ κ のシーケンス)
1. $(a_\alpha)_{\alpha < \kappa}$ が $M$ の要素のシーケンスである場合、そのシーケンスは $M$ の要素になります。特に、$\kappa$ の各サブセットは $M$ にあります。
2. $2^\kappa \le (2^\kappa)^M < j(\kappa) < (2^\kappa)^+$。
3. $U \notin M$。つまり、$M \ne \mathbf{V}$。
:::

::: proof
これはこのセクションの最も難しい証明です。最初に読むときはスキップできます。

*パート 1.* $a_\alpha = [f_\alpha]$ と $\kappa = [h]$ を $h : \kappa \to \kappa$ とします。 $\xi < \kappa$ の場合、$F(\xi)$ をドメイン $h(\xi)$ および $\alpha < h(\xi)$ の値 $F(\xi)(\alpha) = f_\alpha(\xi)$ を持つ関数とします。 @thm:msbl-los とは、$[F]$ は、ドメイン $[h] = \kappa$ を持つ $M$ の関数です。 $\alpha < \kappa$にしましょう。大型セット $\{\xi : h(\xi) > \alpha\}$ のすべての $\xi$ には、$F(\xi)(\alpha) = f_\alpha(\xi)$ があります。したがって、$j(\alpha) = \alpha$ における $[F]$ の値は $[f_\alpha] = a_\alpha$ になります。したがって、$[F]$ がシーケンスになります。 $X \subseteq \kappa$ の場合は、$X$ を表す 0 と 1 のシーケンスを取得します。

*パート 2.* パート 1 により、$M$ と $\mathbf{V}$ は $\kappa$ の同じサブセットを持ちます。 $M$ では、$\mathcal{P}(\kappa)$ と順序数の $(2^\kappa)^M$ の間に全単射があります。つまり、$\mathbf{V}$の$2^\kappa \le (2^\kappa)^M$。 $\kappa$ は $\mathbf{V}$ ではアクセスできないため、順序数 $j(\kappa)$ は $M$ ではアクセスできません。特にそこは強力な制限であり、$\kappa < j(\kappa)$です。ということで$(2^\kappa)^M < j(\kappa)$。関数 $f : \kappa \to \kappa$ の場合、$j(\kappa)$ 以下の各順序数は $[f]$ であり、そのような関数は $\kappa^\kappa = 2^\kappa$ あります。つまり、$|j(\kappa)| \le 2^\kappa$、つまり$j(\kappa) < (2^\kappa)^+$です。

*パート 3.* $U \in M$ だとします。パート 1 では、$\kappa$ から $\kappa$ までのすべての関数が $M$ に含まれるため、セット $W \in M$ を形成します。 $W$ 上のリレーション $f <_U g$ は $U$ から定義されているため、$M$ にあります。 $W$ 上のマップ $f \mapsto [f]$ は、順序数 $j(\kappa)$ に折りたたまれています。 @thm:absm-recursion によるこの地図は $M$ にあります。したがって、$M$ には $W$ から $j(\kappa)$ へのマップがあり、$W$ には $(2^\kappa)^M$ 要素があります。パート 2 では、この順序数は $j(\kappa)$ より小さくなり、$j(\kappa)$ は $M$ の基数になります。これは矛盾です。
:::

パート 2 では、$j(\kappa)$ がどこにあるか、濃度ーまで正確に説明します。 $M$ では、これは大きな基数です。アクセスできず、要素数によって測定できます。 $\mathbf{V}$ では、$2^\kappa$ と次の基数の間にあるため、基数でもありません。したがって、$\mathbf{V}$ は $2^\kappa$ から $j(\kappa)$ へのマップを知っていますが、$M$ は知りません。

## 反射

埋め込みは、$\kappa$ に関するファクトを $M$ から $\kappa$ より下の順序数まで送信します。次の証明は標準的な例です。

::: proposition prop:msbl-many-inaccessibles (κ 以下のアクセスできない基数)
$\kappa$ を測定可能とします。次に、$\kappa$ の下には、アクセスできない基数 $\kappa$ があります。 $U$ が $\kappa$ の通常の限外フィルターの場合、$\{\alpha < \kappa : \alpha \text{ is inaccessible}\} \in U$。
:::

::: proof
$U$ を通常とし、$M$ と $j$ を以前と同様にします。基軸 $\kappa$ は、$\mathbf{V}$ ではアクセスできません。 $M$ でもアクセスできません。$M$ の短いコファイナル マップは $\mathbf{V}$ のものになり、一部の $\mu < \kappa$ の $\mathcal{P}(\mu)^M$ から $\kappa$ へのマップも同様です。 @prop:msbl-identity $\kappa = [\mathrm{id}]$ による。したがって、「$[\mathrm{id}]$ はアクセスできません」は $M$ では当てはまります。 @thm:msbl-los とは、$\{\alpha < \kappa : \alpha \text{ is inaccessible}\} \in U$ を意味します。この大規模なセットには $\kappa$ 要素が含まれています。
:::

したがって、最もアクセス不可能な基数は測定できず、2 番目や $\aleph_1$ 番目も測定できません。同じ方法でさらに多くのことが得られます。$M$ にも当てはまる $\kappa$ の各プロパティは、$\alpha < \kappa$ (@exr:msbl-limits) の大規模なセットにも当てはまります。

限外フィルターなしでも証明を読み取ることができます。 $\alpha < \kappa$ の場合、「$\alpha$ と $j(\kappa)$ の間にアクセスできない基数があります」という文は、$\kappa$ が 1 であるため、$M$ では真になります。 $j(\alpha) = \alpha$ 以降、要素性により $\mathbf{V}$ では「$\alpha$ と $\kappa$ の間にアクセスできない基数があります」となります。

::: pitfall
同じ議論が、$\kappa$ 以下に測定可能な基数が存在することを証明できないのはなぜですか? $\mathbf{V}$ では、基数 $\kappa$ が測定可能です。しかし、$U \notin M$、そしておそらく $\kappa$ の他のウルトラフィルターは $M$ にはありません。その場合、$\kappa$ は $M$ では測定できず、反映するものは何もありません。最小の測定可能な基数では、これが起こることです。
:::

::: check chk:msbl-embedding
1. $\operatorname{crit}(j) = \kappa$ と $X \subseteq \kappa$ とします。 $j(X) \cap \kappa = X$ を表示します。有界 $X$ の $j(X)$ とは何ですか?
2. 通常のウルトラフィルターによるウルトラパワーの順序数 $\kappa + 1$ を表す関数はどれですか? $M$ の $2^\kappa$ を表すのはどれですか?
3. $j$ は $\kappa$ で連続していますか、つまり、$j(\kappa)$ は $\alpha < \kappa$ の $j(\alpha)$ の上限ですか?
4. $j : \mathbf{V} \to M$ を臨界点 $\kappa$ を持つ宇宙の基本埋め込みとする。 $\kappa$ を $\omega$ または $\omega_1$ にすることはできますか?
:::
