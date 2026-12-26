---
title: 「システムFのデータ」
---

システム F には基本型がありませんが、ブール値、数値、ペア、合計、リストを定義できます。考え方は、データを使用して何ができるかによってデータを定義することです。ブール値は任意の型の 2 つの値から選択するために使用されるため、ブール値の型がセレクターの型になります。数値 $n$ は、任意の型で関数 $n$ 回反復するために使用されるため、数値はそれ自体の反復子になります。

## エンコーディング

::: definition def:sysf-encoding (データのエンコーディング)
ブール値、自然数、積、和、リスト、および空の型の型は次のとおりです。
$$ \mathrm{Bool} = \forall X.X \to X \to X, \qquad \mathrm{Nat} = \forall X.(X \to X) \to X \to X, \qquad \bot = \forall X.X, $$
$$ \begin{gathered} A \times B = \forall X.(A \to B \to X) \to X, \qquad A + B = \forall X.(A \to X) \to (B \to X) \to X, \\ \mathrm{List}\,A = \forall X.(A \to X \to X) \to X \to X, \end{gathered} $$
ここで、$X$ は、$A$ または $B$ では空きません。コンストラクタは、以下のライブラリの用語 $\mathrm{true}$、$\mathrm{false}$、数字 $\overline{n} = \Lambda X.\lambda f{:}X \to X.\lambda x{:}X.f^n x$、$\mathrm{succ}$、$\mathrm{pair}$、$\mathrm{inl}$、$\mathrm{inr}$、$\mathrm{nil}$、$\mathrm{cons}$ です。これらは、データ型の**予測的なエンコーディング**です。
:::

::: lean def:sysf-encoding
:::

チェッカーはライブラリのすべてのエントリを型入力し、`sysf -defs` は型を出力します (例: $\mathrm{pair} : \forall A.\forall B.A \to B \to A \times B$ および $\mathrm{map} : \forall A.\forall B.(A \to B) \to \mathrm{List}\,A \to \mathrm{List}\,B$)。

```go file=examples/F7/sysf/encode.go region=sysf-encode
// Defs is the library of encodings. An entry may use the names before it.
var Defs = [][2]string{
    {"id", "ΛX.λx:X.x"},
    {"true", "ΛX.λx:X.λy:X.x"},
    {"false", "ΛX.λx:X.λy:X.y"},
    {"not", "λb:Bool.b [Bool] false true"},
    {"succ", "λn:Nat.ΛX.λf:X → X.λx:X.f (n [X] f x)"},
    {"add", "λm:Nat.λn:Nat.m [Nat] succ n"},
    {"mul", "λm:Nat.λn:Nat.m [Nat] (add n) 0"},
    {"iszero", "λn:Nat.n [Bool] (λb:Bool.false) true"},
    {"pair", "ΛA.ΛB.λa:A.λb:B.ΛX.λk:A → B → X.k a b"},
    {"fst", "ΛA.ΛB.λp:A × B.p [A] (λa:A.λb:B.a)"},
    {"snd", "ΛA.ΛB.λp:A × B.p [B] (λa:A.λb:B.b)"},
    {"inl", "ΛA.ΛB.λa:A.ΛX.λf:A → X.λg:B → X.f a"},
    {"inr", "ΛA.ΛB.λb:B.ΛX.λf:A → X.λg:B → X.g b"},
    {"case", "ΛA.ΛB.ΛC.λs:A + B.λf:A → C.λg:B → C.s [C] f g"},
    {"step", "λp:Nat × Nat.pair [Nat] [Nat] (snd [Nat] [Nat] p) (succ (snd [Nat] [Nat] p))"},
    {"pred", "λn:Nat.fst [Nat] [Nat] (n [Nat × Nat] step (pair [Nat] [Nat] 0 0))"},
    {"nil", "ΛA.ΛX.λc:A → X → X.λn:X.n"},
    {"cons", "ΛA.λh:A.λt:List A.ΛX.λc:A → X → X.λn:X.c h (t [X] c n)"},
    {"map", "ΛA.ΛB.λf:A → B.λl:List A.l [List B] (λa:A.λr:List B.cons [B] (f a) r) (nil [B])"},
    {"append", "ΛA.λk:List A.λl:List A.k [List A] (cons [A]) l"},
    {"rev", "ΛA.λl:List A.l [List A → List A] (λa:A.λk:List A → List A.λr:List A.k (cons [A] a r)) (λr:List A.r) (nil [A])"},
    {"twice", "ΛA.λl:List A.append [A] l l"},
    {"exfalso", "ΛA.λe:∀X.X.e [A]"},
}
```

それぞれのタイプは、そのデータがどのように使用されるかを示します。 $A \times B$ の要素 $p$ は関数 $k : A \to B \to X$ を受け取り、それに 2 つのコンポーネントを与えるため、$\mathrm{fst}$ は $\lambda a.\lambda b.a$ を渡します。 $A + B$ の要素は 2 つの関数を受け取り、そのうちの 1 つを呼び出すため、ケース分析 $\mathrm{case}$ はそれらを渡すだけです。 $\mathrm{cons}$ と $\mathrm{nil}$ で構築されたリスト $[a_1, a_2, a_3]$ は、型が省略された標準形式 $\Lambda X.\lambda c.\lambda n.c\,a_1\,(c\,a_2\,(c\,a_3\,n))$ を持ちます。つまり、$\mathrm{cons}$ の場合は $c$、$\mathrm{nil}$ の場合は $n$ を含むリストの折り畳みです。手順
$$ \mathrm{fst}\,[A]\,[B]\,(\mathrm{pair}\,[A]\,[B]\,a\,b) \twoheadrightarrow_\beta a, \qquad \mathrm{case}\,[A]\,[B]\,[C]\,(\mathrm{inl}\,[A]\,[B]\,a)\,f\,g \twoheadrightarrow_\beta f\,a $$
は、$\beta$ と $\beta\forall$ によって行われた、第 3 章の迂回削減です。空の型 $\bot$ にはエリミネーター $\mathrm{exfalso} : \forall A.\bot \to A$ があり、その引数を $A$ に適用します。

## ブール値と数値

システム F の用語は、redex がない場合は正規形になります。 @lem:cuho-normal-shape と同様に、通常の用語は $\lambda x{:}A.N$、$\Lambda X.N$、または $x\,P_1 \cdots P_k$ であり、各 $P_i$ は通常の用語またはタイプ $[B]$ です。アプリケーションの先頭が変数でない場合、それは何かに適用される $\lambda$ または $\Lambda$ です。型付き用語では、$\lambda$ は用語にのみ適用され、$\Lambda$ はタイプにのみ適用されるため、これはリデックスです。

::: proposition prop:sysf-booleans (閉じた通常のブール値と数値)
1. タイプ $\mathrm{Bool}$ の閉じた正規項は、$\mathrm{true}$ および $\mathrm{false}$ です。
2. タイプ $\mathrm{Nat}$ の閉じた正規項は、$n \ge 0$ および $\Lambda X.\lambda f{:}X \to X.f$ の数値 $\overline{n}$ です。
:::

::: proof
閉じた正規項は、その頭部が自由になるため、引数に適用される変数ではありません。したがって、タイプの一意性により、タイプ $\forall X.A$ の閉じた正規項は $\vdash N : A$ を持つ $\Lambda X.N$ となり、タイプ $A \to B$ の 1 つは $\lambda x{:}A.N$ になります。

1. $\mathrm{Bool}$ の閉じた正規項は、$x : X \vdash N : X \to X$ および $N$ 正規を伴う $\Lambda X.\lambda x{:}X.N$ です。 $N$ が $x\,P_1 \cdots P_k$ の場合、$k = 0$ と $N$ は $X \to X$ ではなく、タイプ $X$ になります。したがって、$N = \lambda y{:}X.N'$ と $x : X, y : X \vdash N' : X$、および $N'$ は、$x$ または $y$ になります。これは、$\lambda$ または $\Lambda$ が $X$ 型を持たず、どちらの変数も引数を取らないためです。
2. $\mathrm{Nat}$ の閉じた正規項は、$f : X \to X \vdash N : X \to X$ を持つ $\Lambda X.\lambda f{:}X \to X.N$ です。 $N = f$、または $N = \lambda x{:}X.N'$ と $f : X \to X, x : X \vdash N' : X$。 2 番目のケースでは、$N'$ は引数に適用される変数で、$N'$ の帰納法により、$N''$ の場合は $x$ または $f\,N''$ となり、一部の $n$ の場合は $N' = f^n x$ になります。
:::

::: lean prop:sysf-booleans
:::

第 6 章のジラールの定理では、すべての閉項は正規形を持ち、@thm:sysf-church-rosser ではこの形は一意です。したがって、$\mathrm{Bool}$ のすべての閉じた項は、$\mathrm{true}$ と $\mathrm{false}$ のいずれかになります。

::: proposition prop:sysf-numerals (数字の算術)
すべてのタイプ $A$、クローズドターム $f : A \to A$ および $a : A$、およびすべての $m, n \ge 0$ の場合:
1. $\overline{n}\,[A]\,f\,a \twoheadrightarrow_\beta f^n a$;
2. $\mathrm{succ}\,\overline{n} \twoheadrightarrow_\beta \overline{n + 1}$、$\mathrm{add}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \overline{m + n}$、$\mathrm{mul}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \overline{m n}$。
3. $\mathrm{iszero}\,\overline{0} \twoheadrightarrow_\beta \mathrm{true}$と$\mathrm{iszero}\,\overline{n + 1} \twoheadrightarrow_\beta \mathrm{false}$。
:::

::: proof
1. 1 つの $\beta\forall$ ステップと 2 つの $\beta$ ステップ。
2. $\mathrm{succ}\,\overline{n}$ は $\Lambda X.\lambda f.\lambda x.f\,(\overline{n}\,[X]\,f\,x)$ に縮小され、バインダーの下のパート 1 は $\overline{n + 1}$ になります。パート 1 では、$\mathrm{add}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \mathrm{succ}^m\,\overline{n}$ (最初のクレームによって $\overline{m + n}$ に減ります) は、$m$ 回使用されました。同様に、$\mathrm{mul}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta (\mathrm{add}\,\overline{n})^m\,\overline{0}$ は、$m$ の帰納により $\overline{m n}$ に減少します。
3. パート 1 では、$\mathrm{iszero}\,\overline{n} \twoheadrightarrow_\beta (\lambda b{:}\mathrm{Bool}.\mathrm{false})^n\,\mathrm{true}$、これは $n = 0$ の場合は $\mathrm{true}$、それ以外の場合は $\mathrm{false}$ に減少します。
:::

::: lean prop:sysf-numerals
:::

第 2 章の数字は 1 つの固定 $A$ に対して $N_A = (A \to A) \to A \to A$ 型を持ち、@prop:stlc-no-predecessor はそれらに先行する数字を定義できないことを示しました。システム F では、すべての型で単一の数値が使用され、$\mathrm{Nat}$ の関数は、$\mathrm{Nat}$ 自体から構築された型で反復できます。先行関数はペアで反復します。$(0, 0)$ から、ステップ $(a, b) \mapsto (b, b + 1)$ が $n$ 回適用すると、$n \ge 1$ に対して $(n - 1, n)$ が得られ、最初のコンポーネントが答えになります。

::: proposition prop:sysf-predecessor (先代)
$\mathrm{pred}\,\overline{0} \twoheadrightarrow_\beta \overline{0}$、およびすべての $n \ge 0$ の $\mathrm{pred}\,\overline{n + 1} \twoheadrightarrow_\beta \overline{n}$。
:::

::: proof
$\mathrm{pair}\,[\mathrm{Nat}]\,[\mathrm{Nat}]\,a\,b$ の場合は $\langle a, b \rangle$、$\mathrm{Nat}$、$\mathrm{Nat}$ のインスタンスの場合は $\mathrm{snd}$ および $\mathrm{fst}$ と書き込みます。 $p \twoheadrightarrow_\beta \langle \overline{a}, \overline{b} \rangle$の場合、$\mathrm{step}\,p \twoheadrightarrow_\beta \langle \mathrm{snd}\,p, \mathrm{succ}\,(\mathrm{snd}\,p) \rangle \twoheadrightarrow_\beta \langle \overline{b}, \overline{b + 1} \rangle$×@prop:sysf-numerals。 $k$ の帰納により、$\mathrm{step}^k \langle \overline{0}, \overline{0} \rangle$ は、$k = 0$ の場合は $\langle \overline{0}, \overline{0} \rangle$ に、$k \ge 1$ の場合は $\langle \overline{k - 1}, \overline{k} \rangle$ に減少します。これで、@prop:sysf-numerals のパート 1 による $\mathrm{pred}\,\overline{n} \twoheadrightarrow_\beta \mathrm{fst}\,(\overline{n}\,[\mathrm{Nat} \times \mathrm{Nat}]\,\mathrm{step}\,\langle \overline{0}, \overline{0} \rangle) \twoheadrightarrow_\beta \mathrm{fst}\,(\mathrm{step}^n \langle \overline{0}, \overline{0} \rangle)$ が作成され、$\mathrm{fst}$ が最初のコンポーネントを取得します。
:::

::: lean prop:sysf-predecessor
:::

コマンド `sysf -norm "pred 3"` は、用語を通常の順序で縮小して出力します。

```text
type      Nat
typed     59 steps: 36 β, 23 β∀; normal true
typed nf  ΛX.λf:X → X.λx:X.f (f x)
erased    36 steps in normal order; normal true
value     2
```

正規形式から値をその型によって読み取ります。 @fig:sysf-pred は、$n = 0, \dots, 10$ のカウントを示します。$n$ の各ユニットには、$10$ $\beta$ ステップと $6$ $\beta\forall$ ステップのコストがかかります。したがって、このエンコードの前身は $n$ では線形に時間がかかりますが、F4 の帰納型の数値ではリカーサの 1 ステップです。

::: figure fig:sysf-pred {fig=f7-sysf-pred width=1.0}
`sysf -norm` からの $n = 0, \dots, 10$ の通常の順序での $\mathrm{pred}\,\overline{n}$ のリダクション ステップ: 入力された用語のすべてのステップと、消去された用語のステップに等しいその $\beta$ ステップ。 $n = 1$ 以降、入力カウントは $16 n + 11$、消去カウントは $10 n + 6$ になります。
:::

システム F が $\mathrm{Nat}$ で定義する関数は、@thm:stlc-schwichtenberg の拡張多項式をはるかに超えています。アッカーマン関数は、$\mathrm{Nat} \to \mathrm{Nat}$ 型での反復によって定義可能です。第 6 章では、定義可能な関数について説明します。

::: check chk:sysf-encodings
1. 最初の引数のインスタンスを 1 つ指定して $\mathrm{and} : \mathrm{Bool} \to \mathrm{Bool} \to \mathrm{Bool}$ を記述します。
2. $\Lambda X.\lambda f{:}X \to X.f$ が数字ではないのはなぜですか?また、どの数字のように動作しますか?
3. リストのエンコードにおける $[a, b]$ はライブラリのどの用語ですか?また、通常形式の $\mathrm{append}\,[A]\,[a]\,[b]$ は何ですか?
:::
