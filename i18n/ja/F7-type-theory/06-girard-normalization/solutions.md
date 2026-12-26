---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:girsn-candidates
1. $(\lambda x.x)\,y$ は $\mathrm{N}_0$ にあります。その削減は $(\lambda x.x)\,y$ または $y$ で終了します。 $(\lambda x.x)\,(\lambda y.y)$ は抽象化 $\lambda y.y$ に帰着するため、そうではありません。
2. $x\,y$ という用語は中立かつ正常であるため、削減されず、CR3 はそれを各候補に入れます。
3. CR2 が失敗しました: $(\lambda x.x)\,(\lambda y.y)$ はニュートラルで SN にあり、そのリダクト $\lambda y.y$ はニュートラルではありません。
:::

::: answer chk:girsn-interpretation
1. いいえ、セットは $\mathrm{SN} \to \mathrm{SN}$ と $\lambda x.x\,x \in \mathrm{SN}$ ですが、$(\lambda x.x\,x)\,(\lambda x.x\,x)$ は $\Omega$ であり、SN にはありません。
2. $[\![\forall Y.X]\!]\rho[X \mapsto R] = \bigcap_{S \in \mathcal{C}} R = R$。$Y$ は $X$ では無料ではないためです。つまり、@prop:girsn-forallによる$[\![\forall X.\forall Y.X]\!]\rho = \bigcap_{R \in \mathcal{C}} R = \mathrm{N}_0$。
3. @prop:girsn-substitution のパート 1: 空集合 $\operatorname{FTV}(A)$ に関して 2 つの評価が一致します。
:::

## ソリューション

::: solution exr:girsn-sets
1. 候補者ではありません。 `ExampleUniverse` が示すように、CR3 は $(\lambda x.x)\,y$ で失敗します。これはニュートラルであり、セット内で $y$ を 1 つ削減します。
2. 候補者ではありません。 CR2 は $(\lambda x.x)\,(\lambda y.y)$ で失敗し、$\lambda y.y$ が削減されます。
3. 候補者です。 CR1 は定義により成立し、CR2 は項とその還元が同じ正規形を持つため成立します。 CR3 の場合、$M$ をセット内のすべてのリダクトでニュートラルにします。続いて$M \in \mathrm{SN}$。 $M$ が正規の場合、その正規形は $M$ となり、中立になります。それ以外の場合、その通常の形式はリダクトの形式であり、$\lambda x.\lambda y.y$ ではありません。
4. 候補者ではありません。 CR3 は、$(\lambda z.z)^4\,x$ で失敗します。これは、$\lambda z.z$ の 4 つのコピーを連続して $x$ に適用し、$(\lambda z.z)\,((\lambda z.z)\,(\cdots\,x))$ と書き込まれます。それは $\nu = 4$ で中立であり、その各リダクトには $\nu = 3$ で 3 つのコピーがあります。
:::

::: solution exr:girsn-universe
$(\lambda x.x\,x)\,(\lambda y.y)$ の世界はこの用語、$(\lambda y.y)\,(\lambda y.y)$ と $\lambda y.y$ であり、$\mathrm{N}_0$ には何もありません。抽象化は中立ではなく、2 つのアプリケーションはそれに帰着します。 $(\lambda x.\lambda y.y)\,((\lambda z.z)\,w)$ のユニバースは今期、$(\lambda x.\lambda y.y)\,w$ と $\lambda y.y$ であり、同じ理由で $\mathrm{N}_0$ にはありません。 $x\,((\lambda y.y)\,z)$ の世界では、指定された項と $x\,z$ の両方の項が $\mathrm{N}_0$ にあります。これらは中立であり、すべてのリダクトには先頭変数 $x$ があります。
:::

::: solution exr:girsn-arrow-example
$N \in \mathrm{N}_0$ にしましょう。 $(\lambda x.x\,x)\,N$ という用語は中立であるため、$\mathrm{N}_0$ の CR3 によって、その還元が $\mathrm{N}_0$ にあれば十分であり、$\nu(N)$ では誘導を使用します。還元は $(\lambda x.x\,x)\,N'$ と $N \to_\beta N'$ (帰納仮説による $\mathrm{N}_0$ に含まれる)、および $N\,N$ です。 $N\,N$ という用語は SN にあります。$N$ は決して抽象化されないため、$N\,N$ の縮小はルートで redex を作成しません。そのため、$N$ の 2 つのコピーの縮小で構成されます。同じ理由で、抽象化で終わることはありません。ということで$N\,N \in \mathrm{N}_0$。 2 番目の部分では、$\lambda x.x\,x \in \mathrm{SN}$ と $(\lambda x.x\,x)\,(\lambda x.x\,x) = \Omega \notin \mathrm{SN}$。
:::

::: solution exr:girsn-church-steps
$B$ タイプの $z : B$ および $M = (\Lambda X.\lambda x{:}X.x)\,[B]\,((\Lambda Y.\lambda y{:}Y.y)\,[B]\,z)$ とします。この削減により、最初の $\beta\forall$-redex、次に 2 番目の $\beta$-redex $(\lambda x{:}B.x)\,((\lambda y{:}B.y)\,z)$ が短縮され、$(\lambda y{:}B.y)\,z$ が得られます。 4 つの項の消去は、$(\lambda x.x)\,((\lambda y.y)\,z)$ で同じ 2 回、$(\lambda y.y)\,z$ で 1 ステップです。 2 つの $\beta\forall$ ステップは、$\Lambda$ を $2$ から $1$、そして $0$ に下げ、$\beta$ ステップは、$0$ のままにします。
:::

::: solution exr:girsn-k
$R$と$S$を候補とする。 $N \in R$ の場合、$\lambda y.N$ という用語は、各 $P \in S$ の $N[y := P] = N \in R$ 以降、@lem:girsn-abstraction の $S \to R$ にあり、名前変更後の $N$ では $y$ が空きません。したがって、$x[x := N] = N$ は、再び補題により $\lambda x.\lambda y.x \in R \to (S \to R)$ を与えます。これはすべての $R$ と $S$ に当てはまります。したがって、この項は両方の交差部分にあります。 $\lambda x.\lambda y.y$ の場合は、$R = \mathrm{N}_0$、$S = \mathrm{SN}$、$N = x \in \mathrm{N}_0$、$P = \lambda z.z \in \mathrm{SN}$ を使用します。 $(\lambda x.\lambda y.y)\,x\,(\lambda z.z)$ という用語は抽象概念 $\lambda z.z$ に帰着するため、$\mathrm{N}_0$ には含まれません。
:::

::: solution exr:girsn-neutral
中立項は、$x$、$x\,(\lambda y.y)$、$(\lambda x.\lambda y.y)\,z$、および $(\lambda x.x\,x)\,y$ です。これは、変数と 3 つのアプリケーションです。 $\lambda x.x$ および $\lambda x.(\lambda y.y)\,x$ という用語は抽象概念です。項の空の縮小は項自体で終わるため、$\mathrm{N}_0$ には抽象化はありません。 $x$ および $x\,(\lambda y.y)$ という用語は通常の用語であり、抽象概念ではないため、$\mathrm{N}_0$ に含まれます。 $(\lambda x.x\,x)\,y$ という用語には $y\,y$ が 1 つ減らされていますが、これは正常であるため、$\mathrm{N}_0$ になります。 $(\lambda x.\lambda y.y)\,z$ という用語は中立ですが、抽象化された $\lambda y.y$ に帰着するため、$\mathrm{N}_0$ には含まれません。
:::

::: solution exr:girsn-cr-graph
$\lambda z.z$ と $\lambda u.u$ には $I$ と書きます。これらはバインドされた変数の名前だけが異なります。したがって、$M = (\lambda x.x\,y)\,(I\,(I\,w))$ となります。グラフには 6 つの項があります。 $M$ という用語には、外側の redex からの $I\,(I\,w)\,y$ と、$I\,(I\,w)$ のいずれかの redex からの $(\lambda x.x\,y)\,(I\,w)$ という 2 つの還元があります。 $I\,(I\,w)\,y$ の両方の redex は $I\,w\,y$ を与えます。 $(\lambda x.x\,y)\,(I\,w)$ という用語には、$I\,w\,y$ と $(\lambda x.x\,y)\,w$ が含まれます。 $I\,w\,y$ と $(\lambda x.x\,y)\,w$ にはそれぞれ $w\,y$ が 1 つ減りますが、これは正常です。つまり、$\nu(w\,y) = 0$、その上の 2 つの項は ​​$\nu = 1$ となり、$M$ の 2 つの縮小は $\nu = 2$ と $\nu(M) = 3$ になります。 6 つの用語はすべてアプリケーションであるため、中立的です。 $R$を候補とする。 CR3 にはリダクションがないため、$w\,y$ が $R$ に配置されます。次に、$I\,w\,y$ と $(\lambda x.x\,y)\,w$ のすべてのリダクトが $R$ にあるため、CR3 がそれらを入力します。次に、CR3 が $M$ の 2 つのリダクトと最後の $M$ を入力します。順序は$\nu$の増加順です。
:::

::: solution exr:girsn-tait-agree
$A$ の誘導により。原子の場合は、$[\![X]\!]\rho = \mathrm{SN} = \mathrm{Red}_X$。 $A \to B$ の場合、両側は $A$ のセット内の $N$ ごとに、$B$ のセット内の $M N$ を持つ $M$ のセットです。帰納法仮説により、$A$ のセットと $B$ のセットが等しくなります。すると、@prop:girsn-arrowは@prop:stlc-reducible-snの$A \to B$、@lem:girsn-abstractionは@lem:stlc-abstraction、$\forall$の場合を除いた@thm:girsn-adequacy、そしてこの$\rho$は@thm:stlc-taitとなります。
:::

::: solution exr:girsn-reach
1. CR1 は定義上成立します。 CR2 の場合、前にステップ $M \to_\beta M'$ を付けた $M$ の削減 $M'$ の削減は、$M$ の削減です。 CR3 の場合、$M$ をニュートラルにして、$R_E$ のすべてのリダクトを設定します。続いて$M \in \mathrm{SN}$。空のリダクションは $M$ で終わりますが、これは抽象化ではないため $E$ ではなく、$M$ の他のすべてのリダクションはリダクションから行われるため、$E$ で終わりません。
2. $E$ の場合、すべての抽象化のセットが $\mathrm{N}_0$ の定義になります。 $E$ が空の場合、条件はすべての項に当てはまります。
3. $E = \{\lambda a.a\}$と$E' = \{\lambda a.\lambda b.b\}$。 $\lambda a.\lambda b.b$ という用語は、$R_E$ にはありますが、$R_{E'}$ にはありません。また、$\lambda a.a$ は、$R_{E'}$ にはありますが、$R_E$ にはありません。
:::

::: solution exr:girsn-nu
$I = \lambda y.y$ と $M = (\lambda x.x\,x)\,(I\,z)$ とします。縮小 $M \to (I\,z)\,(I\,z) \to z\,(I\,z) \to z\,z$ には 3 つのステップがあります。削減は長くなりません。もう 1 つの最初のステップでは $(\lambda x.x\,x)\,z$、次に $z\,z$ が与えられ、$(I\,z)\,(I\,z)$ から各ステップで 2 つの Redexes の 1 つが削除されます。したがって、$\nu(M) = 3$、および `girsn -nu` は、$6$ 項を含む $\nu = 3$ になります。 $\overline{2}\,\overline{0} = (\lambda f.\lambda x.f\,(f\,x))\,(\lambda f.\lambda x.x)$ の場合、最長の削減は次のとおりです。
$$ \overline{2}\,\overline{0} \to \lambda x.\overline{0}\,(\overline{0}\,x) \to \lambda x.\overline{0}\,(\lambda x'.x') \to \lambda x.\lambda x'.x', $$
3つのステップで。通常の順序では、最初に外側の $\overline{0}\,(\cdots)$ を契約し、内側の redex を破棄するため、2 つの手順が必要です。 `girsn -nu` は、$4$ 項を含む $\nu = 3$ を与えます。
:::

::: solution exr:girsn-ack-steps
`girsn -ack 3,4` は $15765$ ステップで $A(3, 4) = 125$ を与え、`girsn -ack 4,0` は $195$ ステップで $A(4, 0) = 13$ を与えます。 $m = 3$ 行に沿ったステップと値の比率は、およそ $7.4$、$14.7$、$30.4$、$62.2$、$126.1$ です。したがって、値とほぼ同じ速度で増加し、ステップは値の 2 乗で増加します。 $A(4, 1) = A(3, 13) = 2^{16} - 3 = 65533$、つまり、$65533$ の数値自体が $1.3 \cdot 10^5$ よりも大きいため、この比率により、計算には $10^5$ よりも多くのシンボルを使用して $10^9$ より多くのステップが必要になります。
:::

::: solution exr:girsn-ack-stlc
$G = \lambda f.\lambda n.n\,f\,(f\,\overline{1})$ と $f : N_A \to N_A$ では、$n$ という用語が $f$ と $f\,\overline{1} : N_A$ に適用されるため、$n : (N_A \to N_A) \to N_A \to N_A = N_{N_A}$ と $G : (N_A \to N_A) \to N_{N_A} \to N_A$ になります。タイプ $B \to B$ と $B = N_A \to N_A$ の場合は、$N_{N_A} = N_A$ が必要になります。 $N_{N_A}$ 形には、本体部品として $N_A$ が含まれており、両者は異なります。 $\mathrm{ack}$ では、2 つのインスタンスが予測不能性を使用しています。 $m\,[\mathrm{Nat} \to \mathrm{Nat}]$ および $n\,[\mathrm{Nat}]$ では、$\mathrm{Nat} = \forall X.(X \to X) \to X \to X$ の量化子は、$\mathrm{Nat}$ を含む型によってインスタンス化されます。インスタンス $n\,[\mathrm{Nat}]$ は、$n$ の型を結果の型と等しくするため、上記の単純な入力をブロックするものです。
:::

::: solution exr:girsn-lean-cr2
@sec:girsn-lean の名前空間 `Girsn` 内:

```lean
variable (App : T → T → T)

def Arrow (R S : T → Prop) : T → Prop :=
  fun m => ∀ n, R n → S (App m n)

theorem arrow_cr2 (hApp : ∀ m m' n, Step m m' → Step (App m n) (App m' n))
    (R S : T → Prop) (hS : Candidate Step Neutral S) :
    ∀ m m', Arrow App R S m → Step m m' → Arrow App R S m' :=
  fun m m' h hs n hn => hS.cr2 _ _ (h n hn) (hApp m m' n hs)
```

その証拠は、@prop:girsn-arrow の CR2 です。`R` の `n` の場合、`App m n` は `S` にあり、`App m' n` に進みます。 Lean 4.36.0 ではファイル チェックが行われ、`#print axioms Girsn.arrow_cr2` は公理を報告しません。 CR1 には `R` の変数が必要で、CR3 には $\nu$ の帰納が必要で、これには `App m n` のリダクションが必要で、したがって `T` のさらなる構造が必要です。
:::

::: solution exr:girsn-closed
1. CR1 は定義上成立します。リダクションでは自由変数が追加されないため、閉じた項のリダクションは閉じられ、SN 内の項のリダクションは SN 内にあるため、CR2 が成り立ちます。変数 $x$ はニュートラルでリダクトがないため、すべてのリダクトは $S_c$ にありますが、$x$ は閉じられていません。したがって、CR3 は $x$ で失敗します。
2. CR1 と CR2 は空セットのメンバーに関するステートメントであるため、空セットに当てはまります。パート 1 と同様に、CR3 は $x$ で失敗します。 $\emptyset \to \mathrm{SN}$ の条件は、各 $N \in \emptyset$ の何かを要求するため、すべての項は $\emptyset \to \mathrm{SN}$ にあり、その中には SN にない $\Omega$ があります。
3. @prop:girsn-arrow の CR1 の証明では、変数 $x$ を $R$ に入れて、$M\,x \in S$ を取得します。 @thm:girsn-girard の証明では、変数 $x_i$ を $[\![A_i]\!]\rho$ に入れて、@thm:girsn-adequacy を $N_i = x_i$ に適用します。どちらのステップでも、@def:girsn-candidate の後のコメントを通じて CR3 を使用します。
:::

::: solution exr:girsn-adequacy-trace
$\Gamma = f : X \to X, x : X$ にしましょう。導出には 7 つの異なる判定があります: $\Gamma \vdash f : X \to X$ (2 回使用)、var による $\Gamma \vdash x : X$、${\to}\mathrm{E}$ による $\Gamma \vdash f\,x : X$ と $\Gamma \vdash f\,(f\,x) : X$、${\to}\mathrm{I}$ による $f : X \to X \vdash \lambda x.f\,(f\,x) : X \to X$ と $\vdash \lambda f.\lambda x.f\,(f\,x) : (X \to X) \to X \to X$、コンテキストが空であるため、${\forall}\mathrm{I}$ による $\vdash \lambda f.\lambda x.f\,(f\,x) : \mathrm{Nat}$。 $R$を候補とし、$\rho X = R$とします。 $F \in R \to R$ と $N \in R$ を考えてみましょう。$x$ は $F$ では空いていません。 3 つのケース var では、再び $F$、$N$、および $F$ が得られます。最初のケース ${\to}\mathrm{E}$ は $F\,N \in R$ を与え、2 番目のケースは $F\,(F\,N) \in R$ を与えます。これは各 $N \in R$ に当てはまります。したがって、最初のケース ${\to}\mathrm{I}$ は、@lem:girsn-abstraction によって $\lambda x.F\,(F\,x) \in R \to R$ を与えます。これは各 $F \in R \to R$ に当てはまります。したがって、2 番目のケース ${\to}\mathrm{I}$ は、補題によって再び $\lambda f.\lambda x.f\,(f\,x) \in (R \to R) \to R \to R$ を与えます。 ${\forall}\mathrm{I}$ の場合は、すべての候補 $R$ を取得し、その項を @fig:girsn-interpretation のルートの集合である $\bigcap_{R \in \mathcal{C}} (R \to R) \to R \to R = [\![\mathrm{Nat}]\!]\rho$ に置きます。
:::

::: solution exr:girsn-predicative
$d(A)$ を $A$ 内のシンボル $\forall$ の数とする。 $C$ に $\forall$ がない場合は、$d(A[X := C]) = d(A) < d(\forall X.A)$ となるため、$d(A)$ とその内部の $A$ での再帰は十分に根拠があります。同じ順序での帰納法により、各セット $\mathrm{Red}_A$ が候補となります。ファミリは空ではないため ($C = X$ を選択)、SN が候補 (@prop:girsn-sn-candidate)、矢印は @prop:girsn-arrow、および交差点は @prop:girsn-forall のパート 1 です。置換 $\theta$ で、各型変数に $\forall$ のない型を置きます。システム F$_0$ の $x_1 : A_1, \dots, x_n : A_n \vdash M : B$ の導出を帰納法によって証明します。このようなすべての $\theta$ とすべての $N_i \in \mathrm{Red}_{A_i\theta}$、$|M|[\vec{x} := \vec{N}] \in \mathrm{Red}_{B\theta}$ について。変数 ${\to}\mathrm{I}$ (@lem:girsn-abstraction あり) および ${\to}\mathrm{E}$ の場合は、@thm:girsn-adequacy と同様です。タイプ $\forall X.A$ の場合、$X$ の名前を変更して、タイプ $\theta Y$ で $Y \ne X$ が発生しないようにし、$\theta_X$ を $\theta$ にし、$X$ は固定のままにします。次に$(\forall X.A)\theta = \forall X.A\theta_X$。 ${\forall}\mathrm{I}$、$B = \forall X.A$の場合は$X$があり、$A_i$は無料です。 $\forall$ のない各 $C$ について、$A_i\theta$ を変更しない $\theta[X \mapsto C]$ の仮説は、$\mathrm{Red}_{(A\theta_X)[X := C]}$ の項を与えるため、交差 $\mathrm{Red}_{\forall X.A\theta_X}$ にあります。 ${\forall}\mathrm{E}$、$B = A[X := C]$ の場合、$C$ には $\forall$ がなく、仮説では $C\theta$ には $\forall$ がないため、項は $\mathrm{Red}_{\forall X.A\theta_X} \subseteq \mathrm{Red}_{(A\theta_X)[X := C\theta]} = \mathrm{Red}_{B\theta}$ になります。 ID $\theta$ と、CR3 によって各候補に含まれる $N_i = x_i$ を取得します。次に、$|M| \in \mathrm{Red}_B \subseteq \mathrm{SN}$、@lem:girsn-erasure は $M \in \mathrm{SN}$ になります。 $\forall$ の句の共通部分は、$\forall$ を持たないタイプによってインデックス付けされたファミリーにわたっており、その各セットは $\forall X.A$ のセットの前に定義されており、すべての候補にわたっているわけではありません。したがって、各 $\mathrm{Red}_A$ は、Tait のメソッドのように、その前にあるセットから定義されます。
:::

::: solution exr:girsn-monotone
1. $A$ の帰納法により、すべてのペア $\rho$、$\rho'$ について、ステートメントのように一度に実行されます。 $A = X$ の場合、オカレンスは正であり、$\rho X \subseteq \rho' X$ です。 $A = Y \ne X$の場合、両側は$\rho Y$になります。 $X$ の負の自由発生がない $A = B \to C$ とします。次に、$B$ には正の値がなく、$C$ には負の値がないため、帰納法仮説により $[\![B]\!]\rho' \subseteq [\![B]\!]\rho$ と $[\![C]\!]\rho \subseteq [\![C]\!]\rho'$ が得られます。 $M \in [\![B \to C]\!]\rho$と$N \in [\![B]\!]\rho'$としましょう。次に、$N \in [\![B]\!]\rho$、つまり $M\,N \in [\![C]\!]\rho \subseteq [\![C]\!]\rho'$ です。ということで$M \in [\![B \to C]\!]\rho'$。 $A = \forall Y.B$ とし、$Y$ は $X$ とは異なる名前に変更します。各候補 $R$ について、評価値 $\rho[Y \mapsto R]$ と $\rho'[Y \mapsto R]$ は、$X$ を除いて一致し、帰納仮説により $[\![B]\!]\rho[Y \mapsto R] \subseteq [\![B]\!]\rho'[Y \mapsto R]$ が得られます。 $R$ 上の交差は包含を維持します。陽性の出現がない場合も同様で、包含物が逆転しています。 $X$ では $X$ が正であるため、$A = X$ は発生しません。
2. $(X \to Y) \to Y$ では、$X \to Y$ では $X$ の出現がマイナスであるため、タイプ全体ではプラスになります。 $\forall Y$ では正の値を維持し、パート 1 が適用されます。
3. $\lambda x.x\,x$ という用語は、@exr:girsn-arrow-example による $\mathrm{N}_0 \to \mathrm{N}_0$ にあり、$\mathrm{SN} \to \mathrm{SN}$ にはありません。 $\lambda x.\lambda y.y$ という項は $\mathrm{SN} \to \mathrm{SN}$ にあります。$N \in \mathrm{SN}$ の場合、$(\lambda x.\lambda y.y)\,N$ を減らすと、いくつかのステップで $N$ が減り、その後、ヘッド リデックスが短縮される可能性があり、通常の項 $\lambda y.y$ が得られるため、有限になります。 $x \in \mathrm{N}_0$ と $(\lambda x.\lambda y.y)\,x$ は抽象化 $\lambda y.y$ に帰着するため、これは $\mathrm{N}_0 \to \mathrm{N}_0$ にはありません。ここで、$X$ は、両方の符号を持つ $X \to X$ 内に発生します。
:::

::: solution exr:girsn-gallier1990
SN には、その削減が $N_i$ の削減であるため、$N_i \in \mathrm{SN}$ を含む各 $x\,N_1 \cdots N_k$ が含まれます。 3 番目の条件では、$(\lambda x.P)\,N\,\vec{N}$ の削減は、ある時点でヘッド redex を縮小し、$P[x := N]\,\vec{N}$ の削減から継続します。または、$P$、$N$、および $N_i$ のみを削減し、これらはそれぞれ SN にあります。したがって、無限の削減は不可能です。飽和集合の矢印 $S \to T$ の場合: 変数 $x$ は $S$ にあるため、$M \in S \to T$ は $M\,x \in T \subseteq \mathrm{SN}$ と $M \in \mathrm{SN}$ を与えます。 $x\,\vec{N}$ という用語を $P \in S \subseteq \mathrm{SN}$ に適用すると、$x\,\vec{N}\,P \in T$ になります。 $P[x := N]\,\vec{N} \in S \to T$ の場合、$Q \in S$ の場合、用語 $P[x := N]\,\vec{N}\,Q$ は $T$ に含まれるため、$(\lambda x.P)\,N\,\vec{N}\,Q \in T$ になります。各条件は空ではない交差点に渡されます。 @lem:girsn-abstraction の場合、すべての $N \in S$ が $P[x := N] \in T$ の場合、$N \in \mathrm{SN}$ 以降、$k = 0$ の 3 番目の条件によって $(\lambda x.P)\,N \in T$ になります。 @prop:girsn-arrow、@prop:girsn-forall、@lem:girsn-abstraction の代わりにこれら 3 つのファクトを使用し、$\mathcal{C}$ を飽和セットのセットに置き換えると、@thm:girsn-adequacy と @thm:girsn-girard は変更されません。すべての候補 $R$ は飽和しています。項 $x\,\vec{N}$ は中立であり、その還元は同じ形式であるため、CR3 による $R$ と $\sum \nu(N_i)$ の帰納になります。 $(\lambda x.P)\,N\,\vec{N}$ と $P[x := N]\,\vec{N} \in R$ および $N \in \mathrm{SN}$ の場合は、CR3 と $\nu(P[x := N]\,\vec{N}) + \nu(N)$ の誘導を使用します。ヘッド ステップは $R$ の項を与え、他のすべてのステップは同じ形式の項を与えます。そのヘッド リダクトは CR2 による $R$ であり、より小さい尺度を持ちます。逆は失敗します。$\lambda a.(\lambda b.b)\,a$ を含む最も飽和度の低いセットには、そのリダクション $\lambda a.a$ が含まれていないため、候補ではありません。
:::
