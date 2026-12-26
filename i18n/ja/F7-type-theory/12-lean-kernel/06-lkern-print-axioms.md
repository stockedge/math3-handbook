---
title: 「宣言で使用されるもの」
---

F4 は、`#print axioms` の出力を証明 (@fig:tac-axioms) に関する事実として読み取ります。ここでは、計算内容を定義し、答えがその考え通りの意味であることを証明し、Lean の外部で、Lean が書き込むファイルから再度計算します。

## 宣言の公理

コマンド `#print axioms` は、ファイル `Lean/Util/CollectAxioms.lean` の関数 `CollectAxioms.collect` です。これらのエッジを使用して、宣言で指定された定数をたどります。

::: definition def:lkern-axiom-dependency (宣言の公理)
環境では、$d$ の型で $c$ が発生する場合、宣言 $d$ は定数 $c$ を *使用*します。また、$d$ が定義、定理、または不透明定数で、その値に $c$ が含まれる場合、または $d$ が帰納型で、$c$ がそのコンストラクターの 1 つである場合は、$c$ も使用されます。リカーサーはその型の定数のみを使用し、商の 4 つの定数は何も使用しません。 **宣言の公理** $d$ ($D(d)$ と書かれる) は、ゼロ以上の使用の連鎖によって $d$ から到達する公理です。
:::

::: lean def:lkern-axiom-dependency
:::

::: proposition prop:lkern-print-axioms (What #print axioms prints) {lean="none: the statement is about the output of a command, which a statement in Lean cannot express"}
環境の宣言 $d$ の場合、`#print axioms d` は、$D(d)$ の名前を `Name.lt` の順序で並べ替えて、`'d' depends on axioms: [a, b, c]` の形式で出力します。$D(d)$ が空の場合は `'d' does not depend on any axioms` の形式で出力します。
:::

::: proof
関数 `collect` は、定数を最大 1 回訪問します。各定数について、その宣言の種類を読み取り、その型の定数、`defnInfo`、`thmInfo`、`opaqueInfo` の値、および `inductInfo` のコンストラクターを参照します。 `ctorInfo` および `recInfo` の場合はタイプのみを参照し、`quotInfo` の場合は何も参照しません。これらは@def:lkern-axiom-dependencyの使用法です。公理はそれ自体の名前をセットに追加します。定数の訪問が終了すると、そのセットが、それを呼び出した定数のセットに追加されます。したがって、最後の $d$ のセットには、$d$ から到達したすべての公理が保持され、他の名前は保持されません。 `collect` は、定数の使用にアクセスする前に、定数を空のリストでマークするため、帰納型やそのコンストラクターなどのサイクルはループせずに停止します。セットは `Name.lt` でソートされて印刷されます。以前のファイルの定数は、それらのファイルがコンパイルされたときに同じ方法で計算されたテーブルで検索されます。
:::

`Name.lt` の順序では、部分数の少ない名前が最初に配置され、部分数が等しい名前が左から比較されます。したがって、F4 の行は `[propext, Classical.choice, Quot.sound]` となります。

::: theorem thm:lkern-axiom-closure (The axioms of a declaration are enough) {lean="none: this library has only the closure of the set of constants, not the claim that the kernel accepts the smaller environment"}
$E$ をカーネルが受け入れる環境とし、$d$ を $E$ の宣言とします。 $E$ からすべての宣言 $e$ と $D(e) \not\subseteq D(d)$ を削除し、結果を $E'$ とします。次に、$d$ は $E'$ 内にあり、カーネルは $E$ の順序で宣言された $E'$ を受け入れます。したがって、$d$ は、公理 $D(d)$ を使用したLeanの定理であり、他にはありません。
:::

::: proof
$D(d) \subseteq D(d)$ なので、宣言 $d$ は $E'$ 内にあります。 $e$ が $c$ を使用する場合、$c$ からのチェーンは $e$ からのチェーンであるため、$D(c) \subseteq D(e)$ になります。したがって、$e$ が $E'$ にある場合、$c$ は $E'$ にあります。 $I$ が存在する場合、帰納型 $I$ のリカーサ $R$ は $E'$ に存在します。その型の名前は $I$ であり、その小前提として、$I$ のコンストラクターとその型の定数があり、これらはすべて $I$ またはそのコンストラクターによって使用されます。 $K$ を、カーネルが独自のコードによって取り込む定数とします。 `Nat`、`Nat.zero`、`Nat.succ`、`String`、`String.ofList`、`Char`、`Char.ofNat`、`List`、`List.nil`、`List.cons`、 `Bool`、`Bool.true`、`Bool.false`、`Eq`。 Lean 4.36.0 では、`#print axioms` はそれぞれの公理を与えないため、$D(k) = \emptyset$ と $K$ は $E'$ に含まれます。 @prop:lkern-nat-literals の操作は $K$ にはありません。カーネルは、用語で名前が付けられている `Nat.land`、`Nat.lor`、および `Nat.xor` のみを使用して計算するためです。`propext` に依存します。

ここで、$E'$ を順番にチェックし、$e$ を次の宣言にします。 $E$ の $e$ のチェックは、$e$ より前の宣言のみを参照し、$E'$ の宣言のみを参照したことを示します。 $e$ の型と値から開始して、型を推論し、項を弱頭部標準形式に置き、それらを比較します (@def:lkern-defeq)。各ステップでは 3 種類の定数のみを導入します。 1 つ目は、(推論またはδステップによる) すでに存在する定数の型または値の定数です。 2 番目は、既に存在するリカーサーのルールと、それが (ι ステップによって) 満たされるコンストラクターのルールの定数です。 3 番目は、$K$ の定数です (リテラル、@prop:lkern-nat-literals の算術、@def:lkern-defeq のステップ 2、または商ルールによる)。ステップ上の帰納法により、各定数は$E'$になります。 $E'$ の宣言は $E$ と同じ型と値を持つため、各ステップで同じ答えが得られ、$e$ のチェックは $E$ と同様に $E'$ でも成功します。
:::

この定理は、`#print axioms` がリストとして信頼できる理由です。リスト外の公理は、証明が受け入れられたまま削除される可能性があります。リストの各公理が必要であるとは言っていません。`Classical.em` が `Quot.sound` をリストするのは、それから `funext` が証明されるからです。 @fig:lkern-axioms は、Mathlib の 3 つの定理の閉包を示します。

::: figure fig:lkern-axioms {fig=f7-lkern-axioms width=1.0}
Mathlib の 3 つの定理の公理。Math3-lean の `#print axioms` によって計算され、公理ごとに 1 つの使用チェーンが含まれます。 `Nat.Prime.two_le` は、`simp` の補題を通じて `propext` を使用します。 `Nat.gcd_comm` は、`Nat.gcd` と `funext` の方程式補題を通じて、`Quot.sound` も使用します。 `Nat.exists_infinite_primes` は 3 つすべてを使用し、`Classical.choice` は `Classical.propDecidable` を経由します。
:::

ハンドブックでは、各関係についてこれをテストしています。math3-lean の `checkaxioms` ステップは、`#print axioms` の出力を読み取り、3 つ以外の名前 (@prop:m3l-axioms-check) では失敗します。

## エクスポート形式

`lean4export` ツールは、Lean ファイルの環境を 1 行に 1 つの JSON オブジェクトとしてテキスト ファイルに書き込みます。それぞれの名前、ユニバース レベル、式には番号が付けられ、後の行ではその番号で参照されるため、何度も出現する用語は 1 回だけ記述されます。行 `"in"` は名前を追加し、`"il"` はレベルを、`"ie"` は式を追加します。これは、部分の代わりに数字を持つ @def:lkern-expression のコンストラクターの 1 つです。他の行では、宣言 (`axiom`、`def`、`thm`、`opaque`、`quot`、または `inductive`) とそのコンストラクターとリカーサーを追加します。 @fig:lkern-export は、エンコードする用語の横に行を置きます。

::: figure fig:lkern-export {fig=f7-lkern-export width=1.0}
値 $\lambda f.\,\lambda x.\,f\,(f\,x)$ のツリーの横にある定義 `twice` のエクスポートの最後の行。式の表の 9 行目から 14 行目は、ツリーをボトムアップに構築します。2 つの de Bruijn 指数、2 つのアプリケーション、および 2 つの λ 項で、それぞれ以前の数値を参照しています。 `def` 行では、型 8、値 14、高さ 1 に名前を付けています。
:::

公理 `N`、`z`、`s`、`P`、`p0`、@fig:lkern-lazy の定義 `twice` と `two`、および 2 つの定理といったプレリュードを除いたLean ファイル `Tiny.lean` を作成しました。 Lean 4.36.0 の `leanexport` (`lean4export` 3.1.0) は、エクスポートを 60 行で記述します。

::: algorithm alg:lkern-export (Reading an export) {lean="none: the algorithm parses export files in JSON, and no such parser is written in Lean"}
入力: エクスポート ファイル。出力: 記述されている環境、または最初の不正な行。

1. 空の名前とレベル 0 に数字 0 を付けて、3 つのテーブルを開始します。
2. 行ごとに、JSON オブジェクトを解析します。
3. フィールド `in`、`il`、または `ie` がある場合は、その中の数値から名前、レベル、または式を作成し、そのフィールドの数値の下に保存します。これらの各数値は、すでにそのテーブルに存在している必要があります。
4. それ以外の場合、これは宣言です。ファイルの順序で、テーブルからビルドし、その名前が新しいことを確認して、環境に追加します。
:::

```go file=examples/F7/lkern/export.go region=lkern-read
// Read reads an export in the format of lean4export 3.1, one JSON object
// a line, in which each line refers only to numbers of earlier lines.
func Read(r io.Reader) (*Env, error) {
    rd := &reader{
        names:  map[int]Name{0: {}},
        levels: map[int]*Level{0: {Op: "zero"}},
        exprs:  map[int]Expr{},
        env:    &Env{ByName: map[string]*Decl{}},
    }
    sc := bufio.NewScanner(r)
    sc.Buffer(make([]byte, 1<<20), 1<<26)
    for sc.Scan() {
        rd.env.Lines++
        line := strings.TrimSpace(sc.Text())
        if line == "" {
            continue
        }
        var o rec
        if err := json.Unmarshal([]byte(line), &o); err != nil {
            return nil, fmt.Errorf("line %d: %v", rd.env.Lines, err)
        }
        if err := rd.line(o); err != nil {
            return nil, fmt.Errorf("line %d: %v", rd.env.Lines, err)
        }
    }
    return rd.env, sc.Err()
}
```

ステップ 3 と 4 は関数 `line` です。まだ定義されていない数値を参照する行はリーダーを停止させるため、ファイルはサイクルを保持できません。 `Tiny.lean` では、リーダーは `s` の前に `P` と `p0` があり、依存関係の順序で 9 つの宣言を見つけます。

::: algorithm alg:lkern-axioms (The axioms of each declaration) {lean="none: the algorithm uses the method of Tarjan on the graph of uses, which is long to write in Lean"}
入力: 環境。出力: 各宣言 $d$ の $D(d)$ (`#print axioms` の形式)。

1. 以下の関数 `Deps` を使用して、@def:lkern-axiom-dependency の使用状況のグラフを作成します。
2. Tarjan の方法で強く接続されたコンポーネントを見つけ、各コンポーネントが使用するコンポーネントの後に終了するようにします。
3. 各コンポーネントについて、その順序で、その中の公理とそのコンポーネントが使用するコンポーネントのセットの和集合を取得し、このセットを各メンバーに与えます。
4. 各セットを `Name.lt` でソートし、`#print axioms` と同様に印刷します。
:::

```go file=examples/F7/lkern/axioms.go region=lkern-deps
// Deps gives the constants that the declaration d uses, as #print axioms
// follows them.
func Deps(d *Decl) []Name {
    var out []Name
    add := func(n Name) { out = append(out, n) }
    if d.Kind != Quot {
        Consts(d.Type, add)
    }
    switch d.Kind {
    case Def, Thm, Opaque:
        Consts(d.Value, add)
    case Inductive:
        out = append(out, d.Ctors...)
    }
    return out
}
```

`Tiny.lean` のエクスポート時に、コマンド `lkern -axioms tiny.ndjson` が出力します。

```text
read 60 lines, 9 declarations
'N' depends on axioms: [N]
'z' depends on axioms: [N, z]
'P' depends on axioms: [N, P]
'p0' depends on axioms: [N, P, p0, z]
's' depends on axioms: [N, s]
'twice' depends on axioms: [N]
'two' depends on axioms: [N, s, z]
'two_eq' depends on axioms: [N, P, s, z]
'lets' depends on axioms: [N, P, s, z]
```

Lean の `#print axioms` は同じ 9 行を出力します。また、`Classical.em`、`Nat.add_comm`、`funext`、`native_decide` を使用するファイルを 13,637 行でエクスポートしました。その上で、プログラムはコマンドで名前を書き込むことができる 397 個の宣言のそれぞれについて `#print axioms` と一致します。

## 独立したチェッカー

**独立したチェッカー**は、@sec:lkern-checking のルールに対応する独自のコードを使用して、エクスポートを読み取り、その中の各宣言を再度チェックするプログラムです。 Lean のカーネルとコードを共有していないため、カーネルのバグはチェッカーに同じバグがある場合にのみ合格します。 Lean のリファレンス マニュアルには、次の [@leanreference2026] がリストされています。

- Lean で書かれた `con-leche` と Rust で書かれた `con-ron` (マニュアルでは検証済みカーネルと呼んでいます)。 `con-leche` のヘルプ テキストには、その定理 `ConLeche.no_proof_of_False` が記載されています。受け入れられる環境には、`False` 型の定数がありません。
- `nanoda`、Chris Bailey 作、Rust で書かれています。
- `lean4lean`、Carneiro によって Lean で再度書かれた Lean のカーネルであり、型理論 [@carneiro2024] の仕様に対して検証された部分が含まれています。

Lean 4.36.0 のツールチェーンのディレクトリ `bin` には、4 つすべてが保持され、さらに、Lean 自体のカーネルでプロジェクトのファイルを再生する `leanchecker` も保持されます。

`Classical.em`、`Nat.add_comm`、`funext`、`propext`、`Quot.sound` のエクスポートで `con-leche`、`con-ron`、`nanoda` を、そのすべての依存関係 (3,981 行) とともに実行しました。 `con-leche` と `con-ron` はそれぞれ、69 の定義、37 の定理、3 つの公理、および 17 の帰納型の 126 の宣言を受け入れました。 `nanoda` は、19 個のコンストラクター、17 個のリカーサー、商の 4 個の定数もカウントするため、型エラーなしで 166 をチェックしました。 `lean4lean` は、互換性のないヘッダーを持つ Lean 4.36.0 のファイルを拒否しました。 `Tiny.lean`、`con-leche`、`con-ron` では、公理 `N` を標準ではない公理として拒否しました。

::: algorithm alg:lkern-check (Checking an export in the kernel of Chapter 9) {lean="none: the algorithm needs the reader of export files, alg:lkern-export, which is not written in Lean"}
入力: @alg:lkern-export によって読み取られる環境。出力: 各宣言のチェックのトレース、または受け入れられなかった、またはフラグメントに含まれていない最初の宣言。

1. 各宣言 $d$ について、順番に、$d$ にユニバース パラメーターがあるか、公理、定義、定理、または不透明な定数ではない場合に停止します。
2. $d$ の型を第 9 章の用語に変換します。インデックスは名前になり、`forallE` と `lam` は Π と λ になり、`letE x A v b` は β-redex $(\lambda x{:}A.\,b)\,v$ になります。リテラルまたは投影は再生を停止します。
3. $d$ が公理の場合、その型が type であることを確認して追加します。
4. それ以外の場合は、値を変換し、第 9 章のカーネルで型と照合してトレースを記録し、$d$ を定義として追加するか、不透明な場合は公理として追加します。
:::

```go file=examples/F7/lkern/check.go region=lkern-check
val, err := Translate(d.Value, used)
if err != nil {
    return log, fmt.Errorf("%s: %v", name, err)
}
k := cic.NewKernel(env)
if err := k.Run(cic.Show(val), cic.Show(ty)); err != nil {
    return log, fmt.Errorf("%s %s rejected: %v", d.Kind, name, err)
}
log = append(log, fmt.Sprintf("%s %s : %s", d.Kind, name, cic.Show(ty)))
for _, l := range k.Log {
    log = append(log, "  "+l)
}
```

`Tiny.lean` では、公理と 2 つの定義の後にコマンド `lkern -check tiny.ndjson` が出力されます。

```text
theorem two_eq : P (s (s z)) → P two
  λ(h : P (s (s z))). h : P (s (s z)) → P (s (s z))
  P (s (s z)) → P (s (s z)) ≡ P (s (s z)) → P two by δ two, δ twice, β, β
  ⊢ λ(h : P (s (s z))). h : P (s (s z)) → P two
theorem lets : P ((λ(y : N). s y) (s z)) → P two
  λ(h : P ((λ(y : N). s y) (s z))). h : P ((λ(y : N). s y) (s z)) → P ((λ(y : N). s y) (s z))
  P ((λ(y : N). s y) (s z)) → P ((λ(y : N). s y) (s z)) ≡ P ((λ(y : N). s y) (s z)) → P two by β, δ two, δ twice, β, β
  ⊢ λ(h : P ((λ(y : N). s y) (s z))). h : P ((λ(y : N). s y) (s z)) → P two
all declarations checked
```

定理は、@fig:lkern-lazy の左パネルの手順で変換によってチェックされます。ステップ 2 は Lean よりも厳密で、`let` を β-redex として読み取ります。したがって、@sec:lkern-checking の例のように、適切に型指定された変数の定義が必要な値は拒否されます。定理 `lets` にはそのような `let` はなく、もう 1 つの β ステップで合格します。

::: check chk:lkern-print-axioms
1. 値が公理を使用していないにもかかわらず、`twice` が公理 `N` に依存するのはなぜですか?
2. `#print axioms` が公理を出力しない定理について、@thm:lkern-axiom-closure は何と言っていますか?
:::
