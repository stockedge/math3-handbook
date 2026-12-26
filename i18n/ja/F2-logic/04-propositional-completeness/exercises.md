---
title: 演習
---

::: exercise exr:psc-not-derivable {level=1}
健全性を利用してそれぞれの主張を示します。対抗モデルをあげてください。

1. $p \to q \nvdash \neg p \to \neg q$
2. $\nvdash (p \to q) \to (q \to p)$
3. $\neg (p \wedge q) \nvdash \neg p$
4. $p \vee q, \ p \to r \nvdash r$
:::

::: exercise exr:psc-consistent-sets {level=1}
これらのセットのうち一貫性があるのはどれですか?一貫性のあるセットの場合は満足のいく割り当てを指定し、一貫性のないセットの場合は $\bot$ の導出を指定します。

1. $\{p \vee q, \ \neg p, \ \neg q\}$
2. $\{p \to q, \ \neg q, \ p \vee q\}$
3. $\{p_n \vee p_{n + 1} : n \in \mathbb{N}\} \cup \{\neg p_n \vee \neg p_{n + 1} : n \in \mathbb{N}\}$
4. $\{p_0\} \cup \{p_n \to \neg p_{n + 1} : n \in \mathbb{N}\} \cup \{p_2 \to p_3\}$
:::

::: exercise exr:psc-maximal-basic {level=1}
$\Gamma$ を最大の一貫したセットとする。表示:

1. $\Gamma$ にはそれぞれのトートロジーが含まれています。
2. $\varphi \vee \psi \in \Gamma$ および $\neg \varphi \in \Gamma$ の場合は、$\psi \in \Gamma$。
3. $\neg \varphi \in \Gamma$ または $\neg \psi \in \Gamma$ の場合に限り、$\neg (\varphi \wedge \psi) \in \Gamma$。
4. セット $\Gamma \setminus \{\varphi\}$ は、$\varphi \in \Gamma$ ごとに最大一貫性がありません。
:::

::: exercise exr:psc-completeness-converse {level=2}
1. @prop:psc-completeness-form の逆を証明します。$\Gamma \models \varphi$ がすべての $\Gamma$ および $\varphi$ に対して $\Gamma \vdash \varphi$ を意味する場合、各一貫したセットは満足可能です。
2. ある式 $\varphi$ に対して $\Gamma \vdash \varphi$ と $\Gamma \vdash \neg \varphi$ の場合に限り、$\Gamma$ が矛盾していることを示します。
3. 各 $\varphi$ の $\Gamma \nvdash \varphi \wedge \neg \varphi$ の場合にのみ、$\Gamma$ が一貫していることを示します。
:::

::: exercise exr:psc-iff-case {level=2}
第 3 章では、$\varphi \leftrightarrow \psi$ を $(\varphi \to \psi) \wedge (\psi \to \varphi)$ と読み替えます。 $\Gamma$ を最大一貫性とします。

1. $\varphi$ と $\psi$ の両方が $\Gamma$ に含まれる場合、またはどちらにも含まれない場合にのみ、$\varphi \leftrightarrow \psi \in \Gamma$ を表示します。
2. 格 $\wedge$ を参照せずに、真理補題 (@lem:psc-truth-lemma) の格 $\leftrightarrow$ を推定します。
:::

::: exercise exr:psc-maximal-is-assignment {level=2}
代入 $v$ の場合、$\Gamma_v$ を $\varphi$ と $\overline{v}(\varphi) = 1$ の式のセットとします。

1. $\Gamma$ を最大一貫性とし、$v$ を @sec:psc-completeness の割り当てとします。 $\Gamma = \Gamma_v$ を表示します。
2. $v \neq u$ が $\Gamma_v \neq \Gamma_u$ を意味することを示します。
3. $v \mapsto \Gamma_v$ は、最大整合集合への代入からの全単射であると結論付けます。
:::

::: exercise exr:psc-infinite-path {level=2}
各セットについて、それがバイナリ文字列のツリーであるかどうかを判断します。それぞれの無限ツリーについて、その無限パスをすべて見つけます。

1. 各シンボル $1$ の後に一度に $0$ が続く文字列、または最後のシンボルです。
2. 文字列 $0^n 1^m$ と $m \leq n$。ここで、$0^n$ は、$n$ シンボル $0$ の文字列です。
3. 少なくともシンボル $1$ と同じ数のシンボル $0$ を含む文字列。
4. $\sigma$ の各最初のセグメントに、シンボル $0$ より多くても 1 つ多いシンボル $1$ が含まれる文字列 $\sigma$。
:::

::: exercise exr:psc-three-valued {level=2}
@prop:psc-peirce-not-intuitionistic の 3 つの値を使用します。

1. $\nvdash_{\mathrm{i}} (\neg p \to \neg q) \to (q \to p)$を表示します。
2. $(p \to q) \vee (q \to p)$ の 3 つの値の割り当てごとに値 $1$ があることを示します。それは$\vdash_{\mathrm{i}} (p \to q) \vee (q \to p)$に続くのでしょうか？
3. $\neg p \vee \neg \neg p$ の 3 つの値の割り当てごとに値 $1$ があることを示します。パート 2 とパート 3 ではその方法についてどのようなことが述べられていますか?
:::

::: exercise exr:psc-finite-cover {level=2}
$\Gamma$ を、各割り当てが $\Gamma$ の少なくとも 1 つの式を満たすような式のセットとする。 $\varphi_1 \vee \dots \vee \varphi_k$ がトートロジーとなるような式 $\varphi_1, \dots, \varphi_k \in \Gamma$ が有限個存在することを示します。セット$\{\neg \varphi : \varphi \in \Gamma\}$には@thm:psc-compactnessを使用してください。
:::

::: exercise exr:psc-konig-from-compactness {level=3}
コンパクト性定理からケーニッヒの補題 (@thm:psc-konig) を証明します。 $T$ をバイナリ文字列の無限ツリーとし、バイナリ文字列 $\sigma$ ごとに変数 $p_\sigma$ を取り、「$\sigma$ はパスの最初のセグメントである」と読み取ります。 3 つのことを表す数式のセット $\Gamma$ を書きます。各 $n$ について、$T$ 内の長さ $n$ の文字列が 1 つだけパス上にあります。 $T$ の外側の文字列はパス上にありません。パス上の文字列の最初のセグメントはパス上にあります。 $\Gamma$ が有限充足可能であることを示します。
:::

::: exercise exr:psc-order-extension {level=3}
@ex:psc-order を完了します。

1. $\Gamma$ を満たす割り当ては、$p_{x, y}$ が true の場合に $x \preceq y$ を含む、$X$ 上の合計順序 $\preceq$ を定義し、$x \leq y$ が $x \preceq y$ を暗黙的に示すことを示します。
2. 有限集合 $Y$ の部分注文が $Y$ の全注文に含まれていることを示します。 $Y$ のサイズと最小限の要素に対して帰納法を使用します。
3. $\Gamma$ が有限充足可能であることを示し、結論を導きます。
:::

::: exercise exr:psc-three-colors {level=3}
ここのグラフは、エッジのセット $E$ を持つ可算な頂点のセット $V$ であり、各エッジは 2 つの頂点のセットです。 $k$ カラーを使用したカラーリングでは、各頂点に $k$ カラーの 1 つが与えられ、各エッジの両端に異なる色が付けられます。 $G$ を、$V$ の各有限サブセット $W$ が、$W$ の頂点間に $E$ のエッジを持ち、$3$ 色で着色されるようなグラフとする。 $G$ に $3$ のカラーリングがあることを示します。一連の式を作成し、その有限部分集合が充足可能であることを確認します。
:::

::: exercise exr:psc-interpolation {level=3}
$\models \varphi \to \psi$ と $q_1, \dots, q_m$ を、$\varphi$ と $\psi$ の両方で発生する変数とします。補間関数は、変数が $\models \varphi \to \chi$ と $\models \chi \to \psi$ の $q_1, \dots, q_m$ の間にある式 $\chi$ です。 $\neg \bot$の場合は$\top$と書きます。

1. 変数 $p$ が $\psi$ ではなく、$\varphi$ にあるとします。 @sec:plf-substitution を $\varphi' = \varphi[\top/p] \vee \varphi[\bot/p]$ に置き換えます。 $\models \varphi \to \varphi'$ と $\models \varphi' \to \psi$ を表示します。
2. $\psi$ で発生しない $\varphi$ の各変数に対してパート 1 の手順を繰り返し、内挿が存在すると結論付けます。
3. $\varphi$ と $\psi$ に共通の変数がない場合、補間関数は何ですか?
:::

::: exercise exr:psc-rows {level=3}
この演習では各トートロジーの導出を構築するため、弱い完全性の 2 番目の証明が得られます。代入 $v$ と変数 $p$ の場合、$v(p) = 1$ の場合は $p^v = p$、$v(p) = 0$ の場合は $p^v = \neg p$ とします。式 $\varphi$ の場合、$\overline{v}(\varphi) = 1$ の場合は $\varphi^v = \varphi$、それ以外の場合は $\varphi^v = \neg \varphi$ とします。

1. $\varphi$ の変数を $p_1, \dots, p_n$ とします。 $\varphi$ の帰納法により、各 $v$ の $p_1^v, \dots, p_n^v \vdash \varphi^v$ を表示します。
2. $\varphi$ をトートロジーとします。 $v$ ごとに $p_1^v, \dots, p_{n - 1}^v \vdash \varphi$ を表示し、$p_n \vee \neg p_n$ (@prop:pnd-excluded-middle) には ${\vee}\mathrm{E}$ を表示します。繰り返して、$\vdash \varphi$ を終了します。
3. パート 2 では、$n$ 変数にパート 1 の派生がいくつ使用されますか?
:::

::: exercise exr:psc-craig {level=4 source=craig1957}
W. クレイグは一次論理の補間定理を証明し、それを使用して定義に関する E. W. ベスの定理の新しい証明を行いました。この演習は、その使用法の命題形式を証明します。 $\Gamma(p, q_1, \dots, q_m)$ を、示されている変数の式の有限セットとします。 $\Gamma(p', q_1, \dots, q_m)$ を、$p$ の代わりに新しい変数 $p'$ を使用した同じセットとします。次のように仮定します。
$$ \Gamma(p, q_1, \dots, q_m) \cup \Gamma(p', q_1, \dots, q_m) \models p \leftrightarrow p'. $$
これは、$\Gamma$ が $q_1, \dots, q_m$ の値から $p$ の値を固定することを示しています。

1. $\gamma$ と $\gamma'$ を 2 つのセットの論理積とします。 $\models (\gamma \wedge p) \to (\gamma' \to p')$を表示します。
2. @exr:psc-interpolation を使用して、$q_1, \dots, q_m$ および $\Gamma(p, q_1, \dots, q_m) \models p \leftrightarrow \chi$ 内の変数を含む式 $\chi$ を検索します。
3. $\Gamma = \{p \to (q_1 \wedge q_2), \ (q_1 \wedge q_2) \to p\}$ と $\Gamma = \{p \vee q_1, \ \neg p \vee \neg q_1\}$ の $\chi$ を検索します。
:::

::: exercise exr:psc-de-bruijn-erdos {level=4 source=debruijn1951}
N. G. de Bruijn と P. Erdős は、有限の部分グラフのそれぞれに $k$ 色がある場合、無限グラフは $k$ 色を持つことを証明しました。 @exr:psc-three-colors の定義を使用しますが、$V$ は任意のサイズのセットとします。

1. @thm:psc-lindenbaum-zorn の定理と、@sec:psc-zorn の任意の変数セットに対する完全性定理を証明します。
2. 有限部分グラフの条件をここまで弱めることはできないことを示します。各有限部分グラフには、部分グラフに応じて $k$ があり、$k$ 色で着色されます。
3. 距離が $1$ の場合、平面の 2 点をエッジで結合します。表示: このグラフに $k$ 色による色付けがない場合、間にエッジがある有限の点セットには何もありません。 $k = 2$ にはこのようなセットを与えてください。
:::

::: exercise exr:psc-post {level=4 source=post1921}
E. ポストは、命題論理が完全である [@post1921] という第 2 の意味を与えました。つまり、崩壊することなく新しい法則として命題論理に追加できる公式はありません。 $\varphi$ をトートロジーではない式とする。自然演繹のルールに、各インスタンス $\varphi[\psi_1/p_1, \dots, \psi_n/p_n]$ を仮定のないリーフとして許可する公理スキームを追加します。新しいシステムが $\bot$ を導出することを示します。

1. $\overline{v}(\varphi) = 0$ で割り当て $v$ を選択します。各変数 $p_i$ を $v(p_i) = 1$ の場合は $\top = \neg \bot$ に、$v(p_i) = 0$ の場合は $\bot$ に置き換えます。インスタンス $\varphi^\circ$ の各割り当ての値が $0$ であることを示します。
2. 旧システムで $\vdash \neg \varphi^\circ$ を表示して終了します。
:::

::: exercise exr:psc-compute-branch {level=2 compute=true}
example/F2/sat の関数 `Branch` を使用するか、部分割り当てのツリーを介して独自の検索を作成します。

1. $\Gamma = \{p \vee q, \neg p, q \to r\}$ で $r$、$q$、$p$ の順序で実行します。ブランチとノード数を報告します。 @fig:psc-partial-assignmentsと比較してください。
2. $\Gamma_n = \{p_n\} \cup \{p_n \to p_i : 1 \leq i < n\}$ にしましょう。 $p_1, \dots, p_n$ の順序で検索を実行し、$n = 4, 8, 12, 16$ については $p_n, \dots, p_1$ の順序で検索を実行します。ノード数を報告し、説明します。
:::
