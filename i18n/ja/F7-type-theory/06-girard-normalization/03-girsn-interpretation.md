---
title: 「型の解釈」
---

各自由変数に候補が与えられると、自由型変数を持つ型が候補として読み取られます。矢印は候補の矢印となり、$\forall X$ はすべての候補にわたる交差点になります。

::: definition def:girsn-interpretation (型の解釈)
評価 $\rho$ は、候補 $\rho X$ を各型変数 $X$ に割り当て、$\rho[X \mapsto R]$ は $\rho$ であり、$X$ は $R$ に送信されます。 $A$ 型の解釈 $[\![A]\!]\rho$ は、$A$ の再帰によって定義されます。
$$ [\![X]\!]\rho = \rho X, \qquad [\![A \to B]\!]\rho = [\![A]\!]\rho \to [\![B]\!]\rho, \qquad [\![\forall X.A]\!]\rho = \bigcap_{R \in \mathcal{C}} [\![A]\!]\rho[X \mapsto R]. $$
:::

::: lean def:girsn-interpretation
:::

$\forall X.A$ の句は $A$ のみを使用し、他の評価も使用するため、定義は型の再帰になります。 @fig:girsn-interpretation は、句をタイプ $\mathrm{Nat}$ に適用します。 @thm:girsn-candidates に示すように、型の解釈は第 3 節の候補 $R$ の中にありますが、定義ではこれは必要ありません。最初の例として、$[\![\forall X.X]\!]\rho$ はすべての候補の共通部分、つまり $\mathrm{N}_0$ と @prop:girsn-forall です。用語 $\lambda x.x$ は $[\![\forall X.X \to X]\!]\rho$ 内にあります。各候補 $R$ および各 $N \in R$ について、用語 $(\lambda x.x) N$ は中立です。その縮小は $N$ であり、$(\lambda x.x) N'$ と $N \to_\beta N'$ の用語であるため、CR3 による $R$ と $\nu(N)$ の誘導になります。 $R = \mathrm{N}_0$ および $N = x$ では、$(\lambda x.\lambda y.y)\,x$ という用語が抽象化された $\lambda y.y$ になるため、$\lambda x.\lambda y.y$ という用語は含まれていません。

::: figure fig:girsn-interpretation {fig=f7-girsn-interpretation width=1.0}
@def:girsn-interpretation が $\rho[X \mapsto R]$ の下の各ノードに与えるセットを含む、ツリーとしての $\mathrm{Nat} = \forall X.(X \to X) \to X \to X$ タイプ。各葉 $X$ は $R$ を与え、各矢印はその 2 つの子の候補の矢印を与え、ルートはすべての候補 $R$ の交差を取ります。
:::

::: theorem thm:girsn-candidates (タイプは候補です)
すべてのタイプ $A$ およびすべての評価 $\rho$ について、セット $[\![A]\!]\rho$ が候補になります。
:::

::: proof
$A$ の誘導により。変数としては、$\rho X$ が候補となります。 $A \to B$ の場合、セット $[\![A]\!]\rho$ と $[\![B]\!]\rho$ は帰納仮説による候補であり、@prop:girsn-arrow による矢印も同様です。 $\forall X.A$ の場合、各 $[\![A]\!]\rho[X \mapsto R]$ は、$A$ の帰納仮説による候補であり、評価は $\rho[X \mapsto R]$ です。 SN が候補 (@prop:girsn-sn-candidate) であるため、ファミリーには少なくとも 1 つのメンバーがあり、その交差は @prop:girsn-forall による候補になります。
:::

::: lean thm:girsn-candidates
:::

帰納仮説はすべての評価に一度に使用されます。 1 つの固定タイプ $A$ の場合、セット $[\![A]\!]\rho$ は、$A$ の各 $\forall$ の項のセットに対する数値と数量子によってコード化された項を使用した 2 次算術の公式によって定義されます。これらの量化子の数は $A$ に応じて増加するため、これらの式はすべてのタイプ $A$ に対して 1 つの式を与えるわけではなく、$A$ の帰納法は 2 次算術の帰納法ではありません。 @sec:girsn-consistency は、これが避けられないことを示しています。@thm:girsn-unprovable によって、他の式ではすべての機能を実行することはできません。

## 代用

ルール ${\forall}\mathrm{E}$ は、$\forall X.A$ をインスタンス $A[X := B]$ に置き換えます。次のセクションの証明におけるその事例には、次の命題が与える事例の解釈が必要です。

::: proposition prop:girsn-substitution (型の置換)
1. それぞれの $X \in \operatorname{FTV}(A)$ が $\rho X = \sigma X$ の場合は、$[\![A]\!]\rho = [\![A]\!]\sigma$ になります。
2. すべてのタイプ $A$ および $B$、$[\![A[X := B]]\!]\rho = [\![A]\!]\rho[X \mapsto [\![B]\!]\rho]$ 用。
:::

::: proof
どちらの部分も、$A$ の帰納法によるもので、すべての評価が一度に行われます。

1. 変数の場合は仮説により成り立ち、$\to$ の場合は帰納仮説から成り立ちます。 $\forall Y.D$ の場合、評価 $\rho[Y \mapsto R]$ と $\sigma[Y \mapsto R]$ は $\operatorname{FTV}(D) \subseteq \operatorname{FTV}(\forall Y.D) \cup \{Y\}$ に関して一致するため、帰納法仮説により各 $R$ に同じセットが与えられ、交差は等しくなります。
2. $\rho' = \rho[X \mapsto [\![B]\!]\rho]$ にしましょう。 $A = X$ の場合、両側は $[\![B]\!]\rho$ であり、変数 $Y \ne X$ の場合、両方とも $\rho Y$ です。 $\to$ のケースは帰納法仮説から導き出されます。 $A = \forall Y.D$ の場合、$Y$ の名前を $Y \ne X$ および $Y \notin \operatorname{FTV}(B)$ に変更します。次に、$A[X := B] = \forall Y.D[X := B]$、および各候補 $R$ について、帰納仮説は次のようになります。
$$ [\![D[X := B]]\!]\rho[Y \mapsto R] = [\![D]\!]\rho[Y \mapsto R][X \mapsto [\![B]\!]\rho[Y \mapsto R]]. $$
パート 1、$[\![B]\!]\rho[Y \mapsto R] = [\![B]\!]\rho$ です。$Y$ は $B$ では無料ではないためです。 $X$ と $Y$ での更新は、$X \ne Y$ 以降の通勤なので、右側は $[\![D]\!]\rho'[Y \mapsto R]$ になります。 $R$ 上の交差点は $[\![A[X := B]]\!]\rho = [\![\forall Y.D]\!]\rho'$ になります。
:::

::: lean prop:girsn-substitution
:::

この命題は、第 5 章の関係解釈のパート 3 である @lem:sysf-relation の形式をとります。 そこでは型が関係として読み取られ、ここでは用語のセットとして読み取られ、どちらの読みでも $\forall$ は読みのすべてのオブジェクトに及びます。

::: check chk:girsn-interpretation
1. $\rho X = \mathrm{SN}$ にしましょう。 $\lambda x.x\,x$は$[\![X \to X]\!]\rho$にありますか?
2. $[\![\forall X.\forall Y.X]\!]\rho = \mathrm{N}_0$ を表示します。
3. $A$ が閉じているときに、$[\![A]\!]\rho$ が $\rho$ に依存しないのはなぜですか?
:::
