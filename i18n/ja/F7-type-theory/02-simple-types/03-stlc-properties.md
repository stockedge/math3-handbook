---
title: 基本特性
---

このセクションでは、後のすべての証明で使用される入力に関する事実を証明します。コンテキストは拡張でき、型付けはルールごとに分解でき、型付けされた用語はその型の変数に代入でき、β ステップは型を維持します。最後の項目は **主題の削減** です。その逆は失敗し、このセクションはそれを示す用語で終わります。

ステートメントは、純粋な λ 項に関して、Curry のスタイルで与えられます。ルールはどちらのスタイルでも同じ形状 (@sec:stlc-rules) を持ち、各証明は一度に 1 つずつルールを通過するため、証明は変更なく Church スタイルで機能します。 2 つのスタイルが異なる場合、声明にはそのように記載されています。

## 弱体化と生成

$\Gamma$ のすべてのエントリ $x : A$ が $\Delta$ のエントリである場合、$\Gamma \subseteq \Delta$ を書き込みます。その場合、$\Delta$ には $\Gamma$ よりも多くのエントリがあり、その順序も異なる可能性があります。

::: proposition prop:stlc-weakening (自由変数と弱体化)
$\Gamma \vdash M : A$ にしましょう。

1. $M$ の自由変数はすべて $\operatorname{dom}(\Gamma)$ にあります。
2. $\Gamma \subseteq \Delta$の場合は$\Delta \vdash M : A$。
3. $\Gamma'$ が $\operatorname{FV}(M)$ の変数を持つ $\Gamma$ の一部である場合、$\Gamma' \vdash M : A$。
:::

::: proof
パート 1 と 2 は、すべての $\Delta$ について一度に $\Gamma \vdash M : A$ の導出の高さに関する帰納法によって証明されます。最後のルールが var の場合、$M = x$ は $\Gamma$ に $x : A$ を含むため、$x \in \operatorname{dom}(\Gamma)$、$x : A$ は $\Delta$ にあるため、var は $\Delta \vdash x : A$ を与えます。最後のルールが ${\to}\mathrm{E}$ の場合、$\operatorname{FV}(P Q) = \operatorname{FV}(P) \cup \operatorname{FV}(Q)$ 以降、両方の部分は 2 つの前提の帰納仮説から導き出されます。

最後のルールが ${\to}\mathrm{I}$ の場合、$M = \lambda x.P$、$A = B \to C$、および $\Gamma, x : B \vdash P : C$。パート 1 では、帰納法仮説により $\operatorname{FV}(P) \subseteq \operatorname{dom}(\Gamma) \cup \{ x \}$ および $\operatorname{FV}(\lambda x.P) = \operatorname{FV}(P) \setminus \{ x \}$ が得られます。パート 2 では、変数 $x$ が $\operatorname{dom}(\Delta)$ にある可能性があります。まず名前を変更します。$\Delta$ や派生のどこにも存在しない $x'$ を選択します。 $\Gamma, x : B \vdash P : C$ の導出のあらゆる場所で $x$ を $x'$ に置き換えると、各ルールはルールのままであるため、同じ高さの $\Gamma, x' : B \vdash P[x := x'] : C$ が導出されます。誘導は高さに関するものであるため、仮説は $\Gamma, x' : B \subseteq \Delta, x' : B$ を使用したこの導出に適用され、$\Delta, x' : B \vdash P[x := x'] : C$ が得られます。次に、${\to}\mathrm{I}$ は $\Delta \vdash \lambda x'.P[x := x'] : B \to C$、および $\lambda x'.P[x := x'] =_\alpha \lambda x.P$ になります。その3は@exr:stlc-strengtheningです。
:::

::: lean prop:stlc-weakening
:::

パート 2 の $\Delta$ は、$\Gamma$ の順序を並べ替えたもので、コンテキストの順序が重要ではないことを示しています。パート 3 では、閉じた型付け可能な用語が空のコンテキストで型を持つことを示します。

::: proposition prop:stlc-generation (生成補題)
1. $\Gamma \vdash x : A$ の場合、$x : A$ は $\Gamma$ 内にあります。
2. $\Gamma \vdash M N : B$ の場合、$\Gamma \vdash M : A \to B$ および $\Gamma \vdash N : A$ を備えたタイプ $A$ があります。
3. $\Gamma \vdash \lambda x.M : C$ と $x \notin \operatorname{dom}(\Gamma)$ の場合、一部の $A$ と $B$ と $\Gamma, x : A \vdash M : B$ の場合は $C = A \to B$。 Church のスタイルでは、$\lambda x{:}A.M$ という用語で、$A$ というタイプが $\lambda$ に書かれているタイプです。
4. 入力可能な用語のすべての部分項は入力可能です。
:::

::: proof
用語の各形式は 1 つのルールのみの結論です。したがって、$\Gamma \vdash M : A$ の導出の最後のルールは、$M$ が変数の場合は var、$M$ がアプリケーションの場合は ${\to}\mathrm{E}$、$M$ が抽象化の場合は ${\to}\mathrm{I}$ です。パート 1 と 2 は var と ${\to}\mathrm{E}$ の前提です。パート 3 の最後のルールは ${\to}\mathrm{I}$ で、一部の $\lambda x'.M' =_\alpha \lambda x.M$ には $\Gamma, x' : A \vdash M' : B$ が前提となります。 @prop:stlc-weakening の証明と同様に、この導出で $x'$ の名前を $x$ に変更すると、$\Gamma, x : A \vdash M : B$ が得られます。パート 4 は、用語の帰納法によってパート 2 および 3 から続きます。アプリケーションの部分は $\Gamma$ の型を持ち、抽象化の本体は $\Gamma, x : A$ の型を持ちます。
:::

::: lean prop:stlc-generation
:::

生成補題は、用語に関する判断からその部分に関する判断に進むために、以下の各証明で使用されます。これが、導出に関する帰納法によるあらゆる証明が、用語に関する帰納法による証明としても読める理由です。

::: proposition prop:stlc-unique-type (型の一意性)
Church のスタイルでは、$\Gamma \vdash M : A$ と $\Gamma \vdash M : A'$ の場合は、$A = A'$ になります。
:::

::: proof
$M$ の誘導により。 $M = x$ の場合、$x : A$ と $x : A'$ は、@prop:stlc-generation のパート 1 によって両方とも $\Gamma$ にあり、$\Gamma$ には $x$ のエントリが 1 つあるため、$A = A'$ になります。 $M = \lambda x{:}B.P$ の場合、パート 3 により、$A = B \to C$ および $A' = B \to C'$、$\Gamma, x : B \vdash P : C$ および $\Gamma, x : B \vdash P : C'$。帰納法仮説により $C = C'$ が得られます。 $M = P Q$ の場合、パート 2 では $\Gamma \vdash P : B \to A$ と $\Gamma \vdash P : B' \to A'$ が得られ、$P$ の帰納仮説では $B \to A = B' \to A'$ が得られるため、$A = A'$ になります。
:::

::: lean prop:stlc-unique-type
:::

カリーのスタイルでは、命題は失敗します: $\vdash \lambda x.x : o \to o$ と $\vdash \lambda x.x : (o \to o) \to o \to o$。抽象化の場合は、証明に $\lambda$ の型が必要な場合です。 Lean は Church のスタイルで、その `#check` は 1 種類の用語を出力します。

```lean
#check fun (x : Nat) => x
#check fun (f : Nat → Nat) (x : Nat) => f (f x)
```

Leanプリントは`fun x => x : Nat → Nat`と`fun f x => f (f x) : (Nat → Nat) → Nat → Nat`。

::: proposition prop:stlc-no-omega (自己申請にはタイプがありません)
変数 $x$ に対して、$x x$ 形式の副項を持つ型指定可能な項はありません。したがって、どのような文脈においても、$\lambda x.x x$、$\Omega = (\lambda x.x x)(\lambda x.x x)$、および $Y = \lambda f.(\lambda x.f(x x))(\lambda x.f(x x))$ という用語には型がありません。
:::

::: proof
@prop:stlc-generation のパート 4 までに、$x x$ に型がないことを示すだけで十分です。 $\Gamma \vdash x x : B$ の場合、パート 2 は $\Gamma \vdash x : A \to B$ および $\Gamma \vdash x : A$ を含むタイプ $A$ を与え、パート 1 は $\Gamma$ の $x : A \to B$ および $x : A$ を与えます。 $\Gamma$ には $x$、$A = A \to B$ のエントリが 1 つあるため。ただし、タイプ $A \to B$ は、ツリーとして、その部分 $A$ よりも多くのノードを持っているため、2 つのタイプは等しくありません。
:::

::: lean prop:stlc-no-omega
:::

## 置換と主題の削減

::: proposition prop:stlc-substitution (入力用の置換補題)
$\Gamma, x : A \vdash M : B$ と $\Gamma \vdash N : A$ の場合は、$\Gamma \vdash M[x := N] : B$。
:::

::: proof
$M$ での帰納により、すべての $\Gamma$ および $B$ を一度に対象にします。 $\Gamma, x : A \vdash M : B$ と $\Gamma \vdash N : A$ にしましょう。

$M = x$ の場合、@prop:stlc-generation のパート 1 による $B = A$、および $M[x := N] = N$ のタイプは $A$ になります。 $M = y$ と $y \ne x$ の場合、$y : B$ は $\Gamma$ にあり、$M[x := N] = y$ は、var による $\Gamma$ のタイプ $B$ を持ちます。 $M = P Q$ の場合、パート 2 では、一部の $C$ に対して $\Gamma, x : A \vdash P : C \to B$ および $\Gamma, x : A \vdash Q : C$ が得られ、帰納仮説により $\Gamma \vdash P[x := N] : C \to B$ と $\Gamma \vdash Q[x := N] : C$ が得られ、${\to}\mathrm{E}$ から $\Gamma \vdash (P Q)[x := N] : B$ が得られます。

$M = \lambda y.P$ の場合は、$y$ の名前を $y \ne x$、$y \notin \operatorname{dom}(\Gamma)$、$y \notin \operatorname{FV}(N)$ に変更します。次に、@def:ulc-substitutionによる$M[x := N] = \lambda y.P[x := N]$。パート 3 では、$B = C \to D$ と $\Gamma, x : A, y : C \vdash P : D$ が示され、@prop:stlc-weakening によって、これも $\Gamma, y : C, x : A \vdash P : D$、および $\Gamma, y : C \vdash N : A$ になります。コンテキスト $\Gamma, y : C$ の帰納仮説は $\Gamma, y : C \vdash P[x := N] : D$ を与え、${\to}\mathrm{I}$ は $\Gamma \vdash \lambda y.P[x := N] : C \to D$ を与えます。
:::

::: lean prop:stlc-substitution
:::

補題は、論理規則の型付き形式です。$B$ が $\Gamma$ および $A$ に続き、$A$ が $\Gamma$ に続く場合、$B$ は $\Gamma$ に続きます。 $A$ の証明は、$B$ の証明が仮定 $A$ を使用した各場所に置かれます。これは第 3 章の置換の読み方です。

::: theorem thm:stlc-subject-reduction (被験者の削減)
$\Gamma \vdash M : A$ と $M \to_\beta N$ の場合は、$\Gamma \vdash N : A$。したがって、$\Gamma \vdash M : A$ と $M \twoheadrightarrow_\beta N$ の場合は、$\Gamma \vdash N : A$ になります。
:::

::: proof
$\to_\beta$ (@def:ulc-beta-eta) の定義に関する帰納法により、すべての $\Gamma$ および $A$ を一度に対象とします。このアイデアを実行するケースは、ルートのステップ $M = (\lambda x.P) Q \to_\beta P[x := Q] = N$ で、名前変更後の $x \notin \operatorname{dom}(\Gamma)$ です。 @prop:stlc-generation のパート 2 では、$\Gamma \vdash \lambda x.P : B \to A$ および $\Gamma \vdash Q : B$ を含むタイプ $B$ が提供されます。パート 3 をこれらの最初のパートに適用すると、$\Gamma, x : B \vdash P : A$ が得られます。 $B \to A = B' \to A'$ は $B = B'$ を強制法するため、$x$ のタイプ $B$ は同じ $B$ です。これで、@prop:stlc-substitution は $\Gamma \vdash P[x := Q] : A$ になります。

他のケースは用語内のステップです。 $M = P Q \to_\beta P' Q = N$ と $P \to_\beta P'$ の場合、パート 2 では $\Gamma \vdash P : B \to A$ と $\Gamma \vdash Q : B$ が与えられます。帰納法仮説は $\Gamma \vdash P' : B \to A$ を与え、${\to}\mathrm{E}$ は $\Gamma \vdash P' Q : A$ を与えます。議論のステップも同じです。 $M = \lambda x.P \to_\beta \lambda x.P' = N$ の場合、パート 3 では $A = B \to C$ と $\Gamma, x : B \vdash P : C$ が得られ、帰納法仮説では $\Gamma, x : B \vdash P' : C$ が得られ、${\to}\mathrm{I}$ では $\Gamma \vdash \lambda x.P' : A$ が得られます。 2 番目の文の後には、歩数に関する帰納法が続きます。
:::

::: lean thm:stlc-subject-reduction
:::

したがって、β ステップは型を保持します。これは、プログラムが実行中に問題を起こさないという型付き言語の特性です。つまり、$A$ 型のプログラムが計算する値も、やはり $A$ 型になります。 Curry のスタイルでは、ステップによって型のセットを大きくすることができます。$N$ は $M$ のすべての型を保持し、さらに多くの型を持つ可能性があります。 `ExampleTypable` は、第 1 章と同様に、サイズが最大 $10$ のすべての閉じたサイズの項に関する定理をテストします。ここで、サイズはツリーのノードの数です。各型付け可能な項 $M$ および各 1 ステップ リダクション $N$ について、@sec:stlc-inference が定義する主要な型を計算し、$N$ が型付け可能であることと、それぞれの型をチェックします。 $M$のは$N$のタイプです。その出力は `10180 6376 5417 301` の行で始まります。

サイズの閉じた項は最大で $10$ あり、そのうちの $6376$ は型付け可能です。全部で $5417$ の 1 ステップ削減があり、テストでは失敗は見つかりませんでした。ペアの $301$ では、リダクトには用語よりも厳密に多くの型があります。検索順で最初のものは、
$$ \lambda x.\lambda y.(\lambda z.y)(y x) \;:\; \alpha \to (\alpha \to \beta) \to \alpha \to \beta, \qquad \lambda x.\lambda y.y \;:\; \alpha \to \beta \to \beta. $$
左側の項は $y$ から $x$ に適用されるため、$y$ の型は引数として $x$ の型を取る必要があります。このステップでは $y x$ が削除され、リダクトでは 2 つのタイプが結び付けられなくなります。

定理の逆である主語拡張は失敗します。型付きリダクションを含む項は型付きである必要がありません。 `ExampleTypable_expansion` は、サイズによって閉じた項を検索します。型がなく、型指定可能なリダクションを持つ最初の項は次のとおりです。
$$ \lambda x.(\lambda y.x)(x x) \to_\beta \lambda x.x \;:\; \alpha \to \alpha. $$
左側にはサブターム $x x$ があるため、@prop:stlc-no-omega による型はありませんが、ステップにより $x x$ が削除されます。関数 $\lambda y.x$ は引数を無視し、引数は型を持たない部分です。したがって、型付け可能な項のセットは縮小では閉じられますが、拡張では閉じられません。型付き微積分には、型なしのものよりも方程式が少なくなります。$(\lambda y.x)(x x) =_\beta x$ は型なし項の間に当てはまりますが、一方の側だけが型付き項です。

::: check chk:stlc-properties
1. @prop:stlc-generation を使用して、空のコンテキストに $\lambda x.\lambda y.x y(y x)$ に型がないことを示します。
2. ステップ $(\lambda x.x)(\lambda y.y) \to_\beta \lambda y.y$ では、リダクトのプリンシパル タイプは $\alpha \to \alpha$ です。左側の用語の主なタイプは何ですか?また、ステップによってタイプのセットが大きくなりますか?
3. @prop:stlc-substitution の証明で条件 $y \notin \operatorname{FV}(N)$ が使用されているのはどこですか?
:::
