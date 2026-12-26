---
title: ソリューション
---

## 小切手の答え

::: answer chk:m3l-layout
1. ライブラリ N1 のファイル `Math3/N1/Ch03Completeness.lean`、ネームスペース `Math3.N1`。
2. はい。 N2 には N1 が必要で、N1 には F1 が必要であるため、F1 は N2 の前提条件のクロージャに含まれます。 @fig:m3l-libraries には、N2 から F1 への矢印のパスがあります。
3. 主要なライブラリは、この本の証明された数学です。 `Exercises` は `sorry` のスタブを保持しており、それをインポートしたメイン ライブラリは誰も証明していないステートメントを使用する可能性があります。演習問題もテキストの後に来るので、テキストに依存してはいけません。
:::

::: answer chk:m3l-attribute
1. `exr:2x2-inverse`のみ。種類 `rmk` は種類のリストに含まれておらず、`def:dot-product-` のスラッグはハイフンで終わります。
2. `sorry`。 `sorryAx` のルールが他の公理のルールよりも先に来ます。いずれにせよ、`Classical.choice` は標準の公理です。
3. Markdown はラベルのみを指定し、Lean名は指定しません。名前を変更すると、`book.json` のエントリのフィールド `name` が変更され、テキストは変わりません。
:::

::: answer chk:m3l-checks
1. 最初のステップであるテキストの検索では、メイン ライブラリで `native_decide` が見つかり、スクリプトが停止されます。このステップが欠落している場合、`native_decide` は 3 つの標準的な公理を超える公理を追加するため、`checkaxioms` は定理を拒否します。
2. チェック自体をテストするため。変更によって `checkaxioms` が壊れ、すべての宣言が受け入れられた場合でも、メイン ライブラリでの実行は成功します。テスト モジュールの実行は、3 つのレポートで失敗するはずですが、プログラムが依然として `sorry` と追加の公理を検出していることを示しています。
3. タイムスタンプを使用すると、同じ入力を 2 回実行すると異なるファイルが生成されます。その場合、ゴールデン テストは実行のたびに失敗し、ハンドブック内の `book.json` のコピーを同じコミットの新しいビルドと比較できなくなります。
:::

::: answer chk:m3l-pin
1. `lean-toolchain` は、`elan` にどのLeanを実行するかを指示します。 `lake-manifest.json` は Mathlib のコミットを保持します。
2. 廃止から 6 か月後の同年 9 月 1 日から。
3. 非推奨の名前は、エイリアスが削除されるまでのみ機能します。 `--wfail` では、名前変更後の最初のバンプで警告によってビルドが停止されますが、エイリアスは新しい名前を指したままなので、修正は簡単に見つかります。
:::

::: answer chk:m3l-book
1. `Math3.A1.finrank_eq_finrank_ker_add_finrank_range`、`Math3/A1/Ch06LinearMaps.lean` の 164 ～ 172 行目。
2. スタブにはラベルがありません。`Exercises` では、ラベルのない宣言で `sorryAx` を使用できます。解決策は `Solutions` にあります。ここでは 3 つの標準公理のみが許可されており、ラベルも付いています。
3. A2、N2、D1、P1。 A2 では 4 つを除くすべてのステートメントがどちらでもありませんが、N2 と D1 ではすべてがそうであり、P1 では第 8 章以降の 90 のステートメントがどちらでもありません。
:::

## 演習の解決策

::: solution exr:m3l-find-ties
- `thm:cauchy-schwarz` は、`Math3/A1/Ch01Vectors.lean`、181 ～ 214 行目、ステータス `proved` の `Math3.A1.cauchy_schwarz` です。
- `thm:rank-nullity` は、`Math3/A1/Ch02Systems.lean`、行 744 ～ 753、ステータス `proved` の `Math3.A1.rank_add_finrank_ker` です。
- `def:orthogonal` は、`Math3/A1/Ch01Vectors.lean`、166 ～ 169 行目、ステータス `stated` の `Math3.A1.Orthogonal` です。
:::

::: solution exr:m3l-read-entry
その公理には、標準ではない `Math3Test.fixtureAxiom` が含まれており、`sorryAx` は含まれていません。セクション 11.2 のルールにより、ステータスは `axiom` です。 A1 では許可されていません。`checkaxioms` は 3 つの標準公理を超える公理を持つメイン ライブラリの宣言を拒否し、`scripts/ci.sh` 内のテキストの検索は `axiom` 行自体を拒否します。
:::

::: solution exr:m3l-labels
- `thm:cauchy-schwarz` はラベルです。
- `thm:Cauchy-Schwarz` はそうではありません。スラッグには大文字が含まれています。
- `exr:2x2` はラベルです。スラグの先頭にも数字を使用できます。
- `alg:-euclid` はそうではありません。スラッグはハイフンで始まります。
- `ex:sum` は種類ではありません: `ex` は種類ではありません。演習の種類は `exr` です。
- `lem:a--b` は定義上のラベルであり、末尾のみハイフンを禁止します。ハイフンが 2 つ連続したスラッグは合法ですが、スタイルが良くありません。
- `def:` はそうではありません。スラッグは空です。
:::

::: solution exr:m3l-extra-axiom
オープンな名前空間により、ソリューションの名前が分離されます。

```lean
namespace F4.Sol

axiom two_pow_ten_ax : (2 : ℕ) ^ 10 = 1024

theorem by_axiom : (2 : ℕ) ^ 10 = 1024 := two_pow_ten_ax

theorem by_native : (2 : ℕ) ^ 10 = 1024 := by
  native_decide

theorem by_decide : (2 : ℕ) ^ 10 = 1024 := by
  decide

#print axioms by_axiom
#print axioms by_native
#print axioms by_decide
```

Lean は次のように出力します。名前空間内では、プレフィックス `F4.Sol` を付けずに公理の名前が書き込まれます。

```text
'F4.Sol.by_axiom' depends on axioms: [propext, two_pow_ten_ax]
'F4.Sol.by_native' depends on axioms: [propext, by_native._native.native_decide.ax_1_1]
'F4.Sol.by_decide' depends on axioms: [propext]
```

`checkaxioms` は、`by_axiom` と `by_native` の両方を拒否します。これは、それぞれが 3 つの標準的な公理を超える公理を使用しているためです。テキストを検索すると、スクリプトはさらに前の `axiom` 行と `native_decide` 行で停止します。 `decide` による証明は成功します。カーネルは $2^{10}$ 自体を計算します。
:::

::: solution exr:m3l-stub
math3-lean では、ステートメントは、演習のラベルを持つ属性 `@[book "exr:..."]` を持つ `Prop` 型の `def` として、名前空間 `Math3.Exercises.F1` の `Math3/Exercises/F1/Ch01Statements.lean` にあります。同じファイル内で、属性なしでスタブが続きます。

```text
theorem productEven : ProductEven := by
  sorry
```

解決策は、名前空間 `Math3.Solutions.F1` の `Math3/Solutions/F1/Ch01Statements.lean` にあり、同じ属性を持ちます。ここで 2 つの部分は、本書のソリューションの名前空間内にあり、`Math3` の外部にあるため、属性を保持できません。

```lean
def ProductEven : Prop :=
  ∀ n : ℕ, 2 ∣ n * (n + 1)

theorem productEven : ProductEven :=
  fun n => (Nat.even_mul_succ_self n).two_dvd

#print axioms productEven
```

`#print axioms` には、3 つの標準公理である `propext`、`Classical.choice`、および `Quot.sound` がリストされているため、`checkaxioms` はその解を受け入れます。
:::

::: solution exr:m3l-imports
1. 失敗: P1 には N1 と D1 が必要で、これらには F1 が必要です。 A1 はこのクロージャーには含まれていません。
2. 合格: N2 には N1 が必要で、N1 には F1 が必要です。
3. 失敗: メイン ライブラリは `Exercises` または `Solutions` をインポートしません。
4. 合格: あるボリュームの解決策は、同じボリュームの演習のステートメントを証明するため、それらをインポートします。
5. パス: コアは Lean、Std、Batteries、Mathlib をインポートする可能性があり、`Mathlib.Order.Basic` は狭いモジュールであり、`Mathlib` のすべてではありません。
:::

::: solution exr:m3l-stated-predicate
`Math3.A1.Orthogonal` は、タイプが `Prop` で終わる定義です。2 つのベクトルに対して命題を与えます。セクション 11.2 の規則によれば、これはステートメントであり、`sorry` も他の公理も使用しないステートメントは `stated` です。 `Math3.A1.dot` は数字を与えるので、`defined` になります。 `stated` エントリはギャップではありません。直交ベクトルの定義は述語であり、それ自体を証明するものは何もありません。ギャップは `sorry` の定理となり、ステータス `sorry` が得られます。
:::

::: solution exr:m3l-solution-form
このステートメントは、`Exercises` の `Prop` タイプの `def` であり、解は `Solutions` のそのタイプの定理です。 math3-lean では、どちらも演習のラベルを持つ属性を持ちます。

```lean
def TraceComm : Prop :=
  ∀ A B : Matrix (Fin 2) (Fin 2) ℝ, (A * B).trace = (B * A).trace

theorem traceComm : TraceComm :=
  fun A B => Matrix.trace_mul_comm A B
```

`book.json` は、ラベルを持つ 2 つのエントリを取得します。ステートメントは、`Exercises` のタイプ `Prop` の `def` であるため、種類は `exercise` であり、ステータスは `stated` です。ソリューションの種類は `solution`、ステータスは `proved` で、そのフィールド `proves` はステートメントに名前を付けます。スタブにはラベルがないため、エントリはありません。
:::

::: solution exr:m3l-renamed
警告では、新しい補題に名前が付けられます。 `Finset.prod_le_prod` のピンには、古い `Finset.prod_le_prod'` の仮説と結論があります。

```lean
example : ¬ BddAbove {p | Nat.Prime p} := Nat.not_bddAbove_setOfPred_prime

example (s : Finset ℕ) (f g : ℕ → ℕ) (h : ∀ i ∈ s, f i ≤ g i) :
    ∏ i ∈ s, f i ≤ ∏ i ∈ s, g i :=
  Finset.prod_le_prod h

end F4.Sol
```

どちらも警告なしでコンパイルされます。 `#print axioms` を使用するには、各例に `theorem` という名前を付けます。
:::

::: solution exr:m3l-golden
ゴールデン テストは失敗します。テスト モジュールの新しい `book.json` には、`tests/golden/fixture.json` にない日付が含まれているため、`diff` は変更を報告します。作成者がゴールデン ファイルに日付を書き込むと、その日はテストに合格しますが、次の日にはテストが失敗します。ハンドブックはさらに失われます。同じコミットの 2 つのビルドでは同じファイルが得られなくなるため、`lean/` のコピーが固定されたコミットからのものであることを比較して確認する人は誰もいません。コミットではすでにバージョンに名前が付けられているため、日付は何も追加しません。
:::

::: solution exr:m3l-axioms-exercises
類似物: $d$ を `Exercises` の宣言とします。次に、`#print axioms d` の各公理が 3 つの標準公理の 1 つである場合、または `sorryAx` および $d$ がラベルを持たない場合、`checkaxioms` は $d$ を受け入れます。

その証拠は@prop:m3l-axioms-checkです。どちらのプログラムも `collectAxioms` で同じリストを計算します。`Exercises` では、プログラムは、$a$ が標準であるか、$a$ が `sorryAx` で $d$ に同数がない場合に、公理 $a$ を正確に許可します。

関数 `collectAxioms` は宣言から始まり、使用するすべての定数を調べて、公理である定数を保持します。公理から開始され、その公理を一度に保持するため、`Math3Test.fixtureAxiom` 上の `#print axioms` は公理自体をリストします。プログラムは公理を含むパッケージのすべての宣言をチェックするため、公理は独自の行を取得します。
:::

::: solution exr:m3l-design
1 つの設計: 属性は、`@[book "thm:x" step "lem:x-1"]` のようにステップのラベルのリストを取得するか、証明の各補題に `thm:x/step-2` などの独自のラベルを取得します。属性には定理のラベ​​ルとステップのラベルが格納されます。次に、`book.json` は、ブループリントと同様に、定理ごとに、Lean名、行、ステータス、およびそれらの間のエッジを含むステップのリストを保持します (第 10 章)。 `mhb check` は、本の校正刷りの各ステップに関係があることを確認できます。また、テキストと Lean のステップが同じグラフを形成していること、および PDF が各ステップでマークを印刷していることを確認することもできます。

コストは跳ね上がります。定理には 1 つのLean名があり、名前を変更すると 1 か所で変更されます。証明は、はるかに頻繁に変更される方法で補題に分割されます。Mathlib の新しい戦術または補題によって、いくつかのステップが短縮され、他のステップはマージまたは消滅します。このような変更が行われるたびに、ステートメントは同じままですが、ステップ レベルでの関係が解消されます。したがって、より細かいタイは、いくつかの中心的なプルーフに対してのみ、コストの価値があります。
:::
