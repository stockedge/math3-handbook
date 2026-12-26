---
title: 入力された項が計算するもの
---

型なし計算では、計算可能なすべての関数が計算されます。このセクションでは、あるタイプの教会数字としてコード化された数値を使用して、型付き微積分が何を計算するかを尋ねます。答えは小さなクラスです。和、積、ゼロのテスト、および先行クラスはありません。このセクションはギャップの理由、全微積分は逃れられないという対角線の議論、そして再帰関数を追加するゲーデルのシステム T へのステップで終わります。

## 型の数字

タイプ $A$ の教会番号 $n$ は、教会スタイルの用語です。
$$ \overline{n}_A = \lambda f{:}A \to A.\lambda x{:}A.f^n x, $$
第 1 章の終わりのリンクセクションにあるように、$f^n x$ は $f$ であり、$x$ に $n$ 回適用されたタイプの $N_A = (A \to A) \to A \to A$ です。その消去は、タイプされていない数字 $\overline{n}$ です。 @sec:stlc-weak と同様に、$N$ は $N_o$ であり、そのセクションの用語 $2_A$ は $\overline{2}_A$ です。タイプが明確な場合は、$\overline{n}_o$ を $\overline{n}$ と書きます。

関数 $f : \mathbb{N}^k \to \mathbb{N}$ は、$N$ 型の $k$ 引数を持つ $\vdash F : N \to \cdots \to N \to N$ を持つ閉じた項 $F$ が満たされる場合、$N$ で定義できます。
$$ F\,\overline{n_1} \cdots \overline{n_k} =_\beta \overline{f(n_1, \dots, n_k)} $$
すべての$n_1, \dots, n_k \in \mathbb{N}$に。 @thm:stlc-strong-normalization とチャーチ ロッサーの定理により、左辺は 1 つの正規形を持ち、$N$ 型の閉じた正規項になります。次の補助定理はそれらをリストします。

::: lemma lem:stlc-closed-normal (タイプ N の通常の終了条件)
タイプ $N = (o \to o) \to o \to o$ の閉じた通常の教会スタイルの用語は、$n \ge 0$ の数字 $\overline{n}$ と用語 $\lambda f{:}o \to o.f$ です。
:::

::: proof
抽象化ではない通常の用語は、変数 $y$ を先頭に持つアプリケーション $y\,M_1 \cdots M_m$ です。これは、先頭の $\lambda$ が redex を作成するためです。閉じた項には自由変数がないため、閉じた正規項は抽象化であり、@prop:stlc-generation によって、$f : o \to o \vdash P : o \to o$ および $P$ 正規を含む $\lambda f{:}o \to o.P$ になります。 $P$ が抽象化でない場合は、コンテキスト内の唯一の変数である $P = y\,P_1 \cdots P_m$ と $y = f$。 $f$ のタイプは $o \to o$ であり、$P$ のタイプは同じ $m = 0$ および $P = f$ であるためです。 $P = \lambda x{:}o.Q$ の場合、$Q$ はコンテキスト $f : o \to o, x : o$ における $o$ 型の正規であり、$o$ は矢印型ではないため、$Q$ は抽象化ではありません。ということで$Q = y\,Q_1 \cdots Q_m$。 $y = x$ の場合、$x$ のタイプは $o$ であるため、$m = 0$ になります。 $y = f$ の場合は、$m = 1$ および $Q = f\,Q_1$、$Q$ と同じ種類の $Q_1$ です。 $Q$、一部の $n$ については $Q = f^n x$、および $\lambda f{:}o \to o.\lambda x{:}o.f^n x = \overline{n}$ のサイズを帰納します。
:::

::: lean lem:stlc-closed-normal
:::

$\lambda f{:}o \to o.f$ という用語は、$\overline{1}$ の η 短縮形であり、数字ではありません。それは以下の役割を果たします。

## 3 つの定義可能な関数

加算、乗算、ゼロのテストは $N$ で定義できます。
$$ \begin{aligned} \mathit{add} &= \lambda m{:}N.\lambda n{:}N.\lambda f{:}o \to o.\lambda x{:}o.m\,f\,(n\,f\,x), \\ \mathit{mul} &= \lambda m{:}N.\lambda n{:}N.\lambda f{:}o \to o.m\,(n\,f), \\ \mathit{zero} &= \lambda n{:}N.\lambda f{:}o \to o.\lambda x{:}o.n\,(\lambda y{:}o.x)\,(f\,x). \end{aligned} $$
合計は $f$ $n$ 回適用され、さらに $m$ 回適用され、積は $n\,f$ $m$ 回適用されます。テストでは、定数関数 $\lambda y.x$ を $f x$、$n$ 回に適用します。$n = 0$ の場合、結果は $f x$ (数値 $1$) となり、それ以外の場合は、結果は $x$ (数値 $0$) になります。 `ExampleValue` は型をチェックし、最初の引数ごとに 1 行ずつ $0, \dots, 3$ の値を計算します。 `Value` は、消去された項を入力されていない数値に適用し、通常の順序で正規化し、結果を数値として読み取ります。

```go file=examples/F7/stlc/expressive.go region=stlc-value
// Value applies the closed term m to the numerals of args, normalizes the
// result in normal order, and reads the normal form as a numeral. It gives
// false if there is no normal form within limit steps or the normal form is
// not a numeral.
func Value(m *ulc.Term, limit int, args ...int) (int, bool) {
    for _, a := range args {
        m = ulc.A(m, Church(a))
    }
    ts, ok := ulc.Reduce(ulc.NormalOrder, m, limit)
    if !ok {
        return 0, false
    }
    return ReadNumeral(ts[len(ts)-1])
}

```

```text
λm:N.λn:N.λf:o→o.λx:o.m f (n f x) true <nil>
0 1 2 3
1 2 3 4
2 3 4 5
3 4 5 6
λm:N.λn:N.λf:o→o.m (n f) true <nil>
0 0 0 0
0 1 2 3
0 2 4 6
0 3 6 9
λn:N.λf:o→o.λx:o.n (λy:o.x) (f x) true <nil>
1 0 0 0
```

単語 `true` は、`Check` がその用語にタイプ $N \to N \to N$ または $N \to N$ を与えることを示します。 @fig:stlc-numerals は 3 つのテーブルを示します。

::: figure fig:stlc-numerals {fig=f7-stlc-numerals width=1.0}
パッケージによって計算された、タイプ $N = (o \to o) \to o \to o$ の数値 $0$ から $3$ 上の項 $\mathit{add}$、$\mathit{mul}$、および $\mathit{zero}$ の値。左、$m + n$。中央、$m \cdot n$。そうです、テストです。$0$ では $1$、他の場所では $0$ です。各テーブルの下には、バインドされた変数の型を省略した、それを計算する項が表示されます。
:::

べき乗がありません。第 1 章では、$\overline{n}\,\overline{m}$ は $\overline{m^n}$ に短縮され、@sec:stlc-weak では、用語 $2_{o \to o}\,2_o$ の型は $N$ になります。しかし、そこでは 2 つの数値の型が $N_{o \to o}$ と $N_o$ と異なり、$N \to N \to N$ 型の項は $m^n$ を計算しません。シュヴィヒテンベルクの定理は、定義可能なものを正確に示しています。

## 拡張多項式

拡張多項式は、これらの規則によって構築された、すべての $k$ に対する関数 $\mathbb{N}^k \to \mathbb{N}$ です。

1. 定数関数 $0$ および $1$、および射影 $(n_1, \dots, n_k) \mapsto n_i$ は拡張多項式です。
2. $f$ と $g$ が $k$ 引数の拡張多項式である場合、$f + g$ と $f \cdot g$ も同様です。
3. $f$、$g$、および $h$ が $k$ 引数の拡張多項式である場合、関数 $\operatorname{ifzero}(f, g, h)$ も同様です。その $\vec{n}$ での値は、$f(\vec{n}) = 0$ の場合は $g(\vec{n})$、そうでない場合は $h(\vec{n})$ になります。

ルール 3 がなければ、これらは自然な係数を持つ多項式になります。これを使用すると、関数は、ゼロのテストによって切り出された有限多くの領域のそれぞれで異なる多項式を取ることができます ($\operatorname{ifzero}(n_1, n_2, n_1 \cdot n_2)$、$n_1 = 0$ の場合は $n_2$、そうでない場合は $n_1 n_2$)。

::: theorem thm:stlc-schwichtenberg (Schwichtenberg) {lean="none: the proof needs the normal forms of all closed terms from numerals to numerals and the extended polynomials, which is long"}
関数 $\mathbb{N}^k \to \mathbb{N}$ は、拡張多項式の場合、単純に型付けされた λ 計算の $N$ で定義できます。
:::

証明のない定理 [@schwichtenberg1975] を述べます。 1 つの方向は @exr:stlc-extended です。上記の 3 つの項と定数および射影により、すべての拡張多項式が得られます。もう一方の方向は、$N \to \cdots \to N \to N$ 型の閉じた正規項を受け取り、@lem:stlc-closed-normal の種類の正規項の分析によってその形式から関数を読み取ります。 1 つの結果にはステートメントだけが必要です。

::: proposition prop:stlc-no-predecessor (No predecessor) {lean="none: the proof needs the theorem of Schwichtenberg, which is not yet in Lean"}
$\operatorname{pred}(0) = 0$ および $\operatorname{pred}(n + 1) = n$ を持つ以前のバージョンは、$N$ では定義できません。 $n \mapsto 2^n$も同様です。
:::

::: proof
まず、1 つの引数のすべての拡張多項式 $f$ は、自然係数を持つ多項式 $p$ と、すべて $n \ge 1$ で一致します。これはルールの帰納法によって証明されます。定数と単位は多項式であり、多項式の和​​と積は多項式です。 $\operatorname{ifzero}(f, g, h)$ の場合、$f$、$g$、$h$ が $n \ge 1$ で多項式 $p$、$q$、$r$ と一致するようにします。 $p$ がゼロ多項式の場合、すべての $n \ge 1$ および $\operatorname{ifzero}(f, g, h)$ の $f(n) = 0$ は、そこで $q$ と一致します。それ以外の場合、$p$ は、あるべき乗 $n^i$ で係数 $c \ge 1$ を持ち、そのすべての係数は自然数であるため、$n \ge 1$ の場合は $p(n) \ge c\,n^i \ge 1$ になります。その後、$\operatorname{ifzero}(f, g, h)$ は $r$ と一致します。

先行関数が定義可能であれば、@thm:stlc-schwichtenberg によって、すべての $n \ge 1$ に対して自然係数を持つ多項式 $p$ と $p(n) = n - 1$ が存在します。多項式 $p(n) - n + 1$ には無限の根があるため、ゼロになり、$p(n) = n - 1$ の定数係数 $-1$ は自然数ではありません。 $2^n$ の場合、$2^n / n^e$ は無制限であるため、すべての $n \ge 1$ に対して $p(n) = 2^n$ をもつ次数 $e$ の多項式 $p$ は不可能です。
:::

チャーチの学生であるクLeanは、1930 年代初頭に、数字のペアを使用した型付けされていない微積分の前身であることを発見しました。型付き微積分では、入力の型が出力よりも大きくなるように数値の型を変更するだけで同じトリックを行うことができます。あるタイプでは失敗します。

## 通訳なし

全体的な微積分は、それ自体の解釈者を保持できません。証明はカントールの [[対角引数|対角引数]] で、$N \to N$ 型の閉項に適用されます。

::: proposition prop:stlc-no-interpreter (通訳なし)
$M \mapsto \ulcorner M \urcorner$ を、タイプ $N \to N$ から $\mathbb{N}$ の閉じた教会スタイルの用語からの任意の 1 対 1 マップとする。タイプ $N \to N \to N$ のクローズターム $E$ はありません。
$$ E\,\overline{\ulcorner M \urcorner}\,\overline{n} =_\beta M\,\overline{n} $$
タイプ $N \to N$ のすべてのクローズターム $M$ およびすべての $n \in \mathbb{N}$ に対して。
:::

::: proof
$E$ をそのような用語とします。後継の$\mathit{succ} = \lambda n{:}N.\lambda f{:}o \to o.\lambda x{:}o.f(n\,f\,x)$とし、$D = \lambda n{:}N.\mathit{succ}\,(E\,n\,n)$とします。次に、$D$ が閉じられ、$\vdash D : N \to N$ になります。 $d = \ulcorner D \urcorner$にしましょう。仮説により得られるのは、
$$ E\,\overline{d}\,\overline{d} =_\beta D\,\overline{d} =_\beta \mathit{succ}\,(E\,\overline{d}\,\overline{d}). $$
用語 $E\,\overline{d}\,\overline{d}$ はタイプ $N$ を持つため、@thm:stlc-strong-normalization と @thm:stlc-subject-reduction により、閉じたタイプ $N$ の標準形式 $P$ になります。 @lem:stlc-closed-normal とは、一部の $k$ または $\lambda f{:}o \to o.f$ では、$P$ は $\overline{k}$ になります。最初のケースでは、$\mathit{succ}\,\overline{k}$ は $\overline{k + 1}$ に減少し、2 番目のケースでは、$\mathit{succ}\,(\lambda f{:}o \to o.f)$ は $\lambda f{:}o \to o.\lambda x{:}o.f(f x) = \overline{2}$ に減少します。いずれの場合も、$P$ は、別の通常項 $\overline{k + 1}$ または $\overline{2}$ にβ変換できます。これは、チャーチ・ロッサーの定理 (@prop:ulc-unique-normal-form) に従う正規形の一意性と矛盾します。
:::

::: lean prop:stlc-no-interpreter
:::

型なし微積分では、計算可能なコーディングに対して $E$ などの項が存在します。これは、その微積分がすべての計算可能な関数を計算するためです。そこで議論は決裂する。項 $E\,\overline{d}\,\overline{d}$ は正規形を持つ必要はなく、方程式 $X =_\beta \mathit{succ}\,X$ には解 $X = Y\,\mathit{succ}$ がありますが、解はありません。したがって、すべての項が正規化される微積分はそれ自体を解釈することができず、それ自体を解釈する微積分には正規化されない項が含まれます。Leanは、`partial` と `unsafe` の定義以外のチェックされた定義が終了する必要があり、そのカーネルがLeanの外部で書かれているため、この意味では完全です。

## システムTへのステップ

拡張多項式と計算可能な関数の間のギャップは、F4 ([[recursor|recursor]]) のように、リカーサーを使用して基本型として自然数を追加することによって部分的に埋められます。ゲーデルのシステム T には、定数 $0 : \mathbb{N}$ および $S : \mathbb{N} \to \mathbb{N}$ を持つ基本タイプ $\mathbb{N}$ があり、各タイプ $A$ に対して 2 つのステップを持つ定数 $R_A : A \to (\mathbb{N} \to A \to A) \to \mathbb{N} \to A$ があります。
$$ R_A\,a\,g\,0 \to a, \qquad R_A\,a\,g\,(S\,n) \to g\,n\,(R_A\,a\,g\,n). $$
前身は $R_{\mathbb{N}}\,0\,(\lambda n.\lambda r.n)$ です。すべての基本的な再帰関数は定義可能であり、$R_{\mathbb{N} \to \mathbb{N}}$ では、どの関数よりも速く成長する Ackermann 関数も定義可能です。 Tait の方法は依然として強力な正規化 (@exr:stlc-tait1967) を証明しており、上記の対角線の議論により、System T は依然としてすべての計算可能な関数を定義しているわけではありません。 Lean の `Nat.rec` は依存型の再帰型 $R_A$ であり、第 8 章では帰納型の宣言から派生しています。

::: check chk:stlc-expressive
1. $\mathit{zero}\,\overline{0}$ と $\mathit{zero}\,\overline{2}$ を通常の形式に還元します。
2. $\lambda n{:}N.\lambda f{:}o \to o.\lambda x{:}o.n\,(\lambda y{:}o.f x)\,x$ で定義されている関数はどれですか?拡張多項式でしょうか？
3. $\lambda f{:}o \to o.f$ という用語はなぜ数字ではないのでしょうか?また、それはどの数字と η に等しいのでしょうか?
:::
