---
title: 演習
---

::: exercise exr:girsn-sets {level=1}
これらのセットのうちどれが候補ですか?そうでないものごとに、失敗する条件と失敗する条件に名前を付けます。

1. 標準形式の SN の項のセット。
2. SN の中立項のセット。
3. 標準形式が $\lambda x.\lambda y.y$ ではない SN の項の集合。
4. $M \in \mathrm{SN}$ と $\nu(M) \le 3$ という用語のセット。
:::

::: exercise exr:girsn-universe {level=1}
$(\lambda x.x\,x)\,(\lambda y.y)$、$(\lambda x.\lambda y.y)\,((\lambda z.z)\,w)$、および $x\,((\lambda y.y)\,z)$ で `girsn -least` を実行します。各ユニバースの各用語について、それが $\mathrm{N}_0$ に含まれる理由、または含まれない理由を述べてください。
:::

::: exercise exr:girsn-arrow-example {level=1}
$\lambda x.x\,x$ が $\mathrm{SN} \to \mathrm{SN}$ ではなく、$\mathrm{N}_0 \to \mathrm{N}_0$ にあることを示します。
:::

::: exercise exr:girsn-church-steps {level=1}
システム F の項 $M$ をチャーチ風に、消去が 1 ステップの 3 ステップ削減の項を与えます。削減のどのステップで @lem:girsn-erasure のカウント $\Lambda(M)$ が減少しますか?
:::

::: exercise exr:girsn-k {level=1}
@thm:girsn-adequacy を使用しない場合、$\lambda x.\lambda y.x$ は $[\![\forall X.\forall Y.X \to Y \to X]\!]\rho$ 内にあり、$\lambda x.\lambda y.y$ は存在しないことを示します。
:::

::: exercise exr:girsn-neutral {level=1}
$x$、$\lambda x.x$、$x\,(\lambda y.y)$、$(\lambda x.\lambda y.y)\,z$、$(\lambda x.x\,x)\,y$、$\lambda x.(\lambda y.y)\,x$ のどれが中立ですか? $\mathrm{N}_0$ にあるのはどれですか?
:::

::: exercise exr:girsn-cr-graph {level=1}
$M = (\lambda x.x\,y)\,((\lambda z.z)\,((\lambda u.u)\,w))$の縮小グラフを描き、その各項の$\nu$を与えます。次に、@fig:girsn-conditions のように、$M$ がすべての候補に含まれていることを CR3 のみで示します。 CR3 は用語をどの順序で並べますか?
:::

::: exercise exr:girsn-tait-agree {level=2}
単純に型付けされた λ 計算の原子を型変数として読み取ります。すべての $X$ を $\rho X = \mathrm{SN}$ とします。単純型 $A$ ごとに $[\![A]\!]\rho = \mathrm{Red}_A$ または @def:stlc-reducible であることを示します。 @thm:girsn-girard の証明のどのステップが @thm:stlc-tait の証明になりますか?
:::

::: exercise exr:girsn-reach {level=2}
$E$ を抽象化のセットとし、$R_E$ を $M \in \mathrm{SN}$ の項のセットとし、$M$ の縮小が $E$ の項で終了しないようにします。

1. $R_E$ が候補であることを示します。
2. $E$ がすべての抽象化のセットである場合は $R_E = \mathrm{N}_0$、$E$ が空の場合は $R_E = \mathrm{SN}$ であることを示します。
3. $R_E$ と $R_{E'}$ が互いに含まれないような、抽象化の 2 つのセット $E$ と $E'$ を見つけます。
:::

::: exercise exr:girsn-nu {level=2}
$\nu((\lambda x.x\,x)\,((\lambda y.y)\,z))$ を手動で計算し、その長さを短縮します。次に、消去された $\overline{2}\,\overline{0}$ の最長の短縮を書き込み、通常の順序が短い理由を述べます。 `girsn -nu` で両方の値を確認します。
:::

::: exercise exr:girsn-ack-steps {level=2}
`ExampleAckF` は、$n \le 3$ に対する $\mathrm{ack}\,\overline{3}\,\overline{n}$ の手順を示します。 $\mathrm{ack}\,\overline{3}\,\overline{4}$ の手順と、`girsn -ack` を使用した $\mathrm{ack}\,\overline{4}\,\overline{0}$ の手順を見つけます。行 $m = 3$ に沿ってステップと値の比率を比較し、$\mathrm{ack}\,\overline{4}\,\overline{1}$ の計算が不可能である理由を説明します。
:::

::: exercise exr:girsn-ack-stlc {level=2}
第 2 章の数字 $N_A = (A \to A) \to A \to A$ に $f : N_A \to N_A$ を使用して、単純に入力された λ 計算に @prop:girsn-ackermann の項 $G$ を入力してみます。 $G$ は $B = N_A \to N_A$ を持つ $B \to B$ 型を持つことができないので、反復 $m\,G\,\mathrm{succ}$ にはこの形式の単純型が存在しないことを示します。 $\mathrm{ack}$ のどのインスタンスが予測不能性を使用していますか?
:::

::: exercise exr:girsn-lean-cr2 {level=2}
@sec:girsn-lean のLean コードに関数 `App : T → T → T` と、`Step m m'` が `Step (App m n) (App m' n)` を与えるという仮説を追加します。 @sec:girsn-candidates の矢印 `Arrow R S` を定義し、`S` が候補の場合に CR2 を証明します。 `lake env lean` を使用してマシン上でコンパイルします。
:::

::: exercise exr:girsn-closed {level=2}
この演習では、候補に変数を含める必要がある理由を示します。

1. $S_c$ を SN の閉じた項のセットとする。 $S_c$ は CR1 と CR2 を満たしますが、CR3 は満たさないことを示します。
2. 空のセットは CR1 と CR2 を満たし、セット $\emptyset \to \mathrm{SN}$ は CR1 を満たさないことを示します。
3. この章の証明のうち、候補の変数を使用する 2 つのステップに名前を付けてください。
:::

::: exercise exr:girsn-adequacy-trace {level=2}
カリー風に $\vdash \lambda f.\lambda x.f\,(f\,x) : \mathrm{Nat}$ を導出してください。次に、@fig:girsn-adequacy が $\lambda x.x$ に対して行うのと同じように、@thm:girsn-adequacy の証明に従います。各判断について、証明のどのケースが適用され、どの事実が与えられるかを言います。
:::

::: exercise exr:girsn-predicative {level=3}
システム F$_0$ をシステム F とし、ルール ${\forall}\mathrm{E}$ を $\forall$ を含まないタイプ $C$ に制限します。定義は、$A$ のシンボル $\forall$ の数に対する再帰によって純粋な項の $\mathrm{Red}_A$ を設定し、その後 $A$ に設定します。 $\mathrm{Red}_X = \mathrm{SN}$、$\mathrm{Red}_{A \to B} = \mathrm{Red}_A \to \mathrm{Red}_B$、および $\mathrm{Red}_{\forall X.A}$ を、$\forall$ を含まないすべてのタイプ $C$ の $\mathrm{Red}_{A[X := C]}$ に含まれる項のセットとする。これらのセットを使用して、システム F$_0$ で入力可能なすべての用語が強力に正規化されていることを証明します。定義にすべての候補に対して数量詞が必要ない理由を説明してください。
:::

::: exercise exr:girsn-monotone {level=3}
型内の $X$ の自由な出現には符号が付いています。タイプ $X$ 内の $X$ の出現は正です。 $A \to B$ では、ポジティブなオカレンスは $A$ のネガティブなオカレンスと $B$ のポジティブなオカレンスであり、ネガティブなオカレンスは $A$ のポジティブなオカレンスと $B$ のネガティブなオカレンスです。 $Y \ne X$と$\forall Y.A$は$A$のものです。 $\rho$ と $\rho'$ を、$X$ を除いて $\rho X \subseteq \rho' X$ と一致する評価とする。

1. $X$ に $A$ に負のフリー オカレンスがない場合は $[\![A]\!]\rho \subseteq [\![A]\!]\rho'$ を示し、$X$ に $A$ に正のフリー オカレンスがない場合は $[\![A]\!]\rho' \subseteq [\![A]\!]\rho$ を示します。
2. $[\![\forall Y.(X \to Y) \to Y]\!]\rho$ は $\rho X$ とともに増加すると推測します。
3. $\rho X = \mathrm{N}_0$ と $\rho' X = \mathrm{SN}$ について、$[\![X \to X]\!]\rho$ と $[\![X \to X]\!]\rho'$ のどちらにも他方が含まれていないことを示します。
:::

::: exercise exr:girsn-gallier1990 {level=4 source=gallier1990}
項のセット $S$ は、$S \subseteq \mathrm{SN}$ の場合、すべての変数 $x$ およびすべての $N_1, \dots, N_k \in \mathrm{SN}$ について $x\,N_1 \cdots N_k \in S$ の場合、および $P[x := N]\,N_1 \cdots N_k \in S$ および $N \in \mathrm{SN}$ の場合は常に $(\lambda x.P)\,N\,N_1 \cdots N_k \in S$ の場合、飽和します。 SN が飽和していること、飽和集合が @sec:girsn-candidates の矢印と空でない交差の下で閉じていること、飽和集合に対して @lem:girsn-abstraction が成り立つことを示します。 @thm:girsn-girard の証明は候補の代わりに飽和集合を使用しても機能すると結論付けます。すべての候補者は飽和していますか?
:::
